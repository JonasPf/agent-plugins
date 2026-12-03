// web_fetch retrieves what a server sends and returns it as text. No browser,
// no scripts: one request, and whatever came back.
//
// It is the cheap half of a pair. web_browse runs the page in a browser, which
// answers correctly for everything and costs a hundred times as much; this
// answers correctly for an API, a document, a feed, a README — most of what is
// actually asked for — in a few milliseconds.
//
// What makes the pair safe is that this one can tell when it was the wrong
// choice. Its predecessor was a silent fallback inside the browser tool: a page
// whose text had not been written yet came back as the shell it ships as, and
// whoever asked could not tell that from a page that says little. So the shape
// is the same and the honesty is new — the result says when the page looks
// unfinished, and the caller decides whether to spend a browser on it.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/JonasPf/agent-plugins/internal/serve"
	"github.com/JonasPf/agent-plugins/internal/sniff"
	"github.com/JonasPf/agent-plugins/internal/web"
)

type args struct {
	URL   string `json:"url"`
	Links bool   `json:"links"`
}

const (
	limit    = 40000
	maxBytes = 2 << 20
	// Long enough for a slow server, short enough that a hung one does not eat
	// the call's whole timeout and leave nothing to report.
	wait = 20 * time.Second
)

// tryBrowse is appended to a body that looks unfinished. It names the tool
// rather than describing it, because the reader is choosing what to call next.
const tryBrowse = "\n\n---\n[web_fetch] This page's text appears to be written by its scripts, " +
	"which did not run here — what is above may be only the shell the server ships. " +
	"Call web_browse on the same URL to read the page as a person would see it."

// afterFailure is appended to an error. A fetch that failed is the moment the
// caller most needs to know the other tool exists: the note above appears only
// on a page that came back readable, so a refusal, a 404, or a handshake that
// failed left the model with nothing to try next — and what it tried next was
// this tool again, on another URL, until it ran out of guesses.
//
// It says when to stop, too. A browser is one more attempt, not an unlimited
// one, and a page neither tool can reach is a page to find another way.
const afterFailure = "\n\n[web_fetch] A browser may still reach it: the page may be served " +
	"only to one, or assembled by scripts this request did not run. Call web_browse on the " +
	"same URL. If that fails too, this page is out of reach — look for the information " +
	"elsewhere rather than fetching this URL again."

// nothingThere is appended instead where a browser would be told the same: no
// such name, or no page at the address. What is left is to find the right one,
// and a made-up one rarely is.
const nothingThere = "\n\n[web_fetch] There is nothing at this address, and a browser would " +
	"be told the same. Do not guess another: find the right one by searching, or fetch a page " +
	"that links to it with links set to true."

func advice(err error) string {
	var dns *net.DNSError
	if errors.As(err, &dns) && dns.IsNotFound {
		return nothingThere
	}
	return afterFailure
}

func webFetch(ctx context.Context, raw json.RawMessage) (string, error) {
	var a args
	if err := serve.Args(raw, &a); err != nil {
		return "", err
	}
	url := strings.TrimSpace(a.URL)
	if url == "" {
		return "", errors.New("url is required")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	// The request is not disguised. Nothing here pretends to be a browser it is
	// not, and a site that declines to serve the agent is reported as declining.
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; agent/0.1)")
	client := &http.Client{Timeout: wait}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%s%s", err, advice(err))
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return "", fmt.Errorf("%s%s", err, afterFailure)
	}
	// A status is part of the answer, not a reason to say nothing: a 404 page and
	// a 500 page both carry text worth reading, and hiding the code behind them
	// would leave a caller unable to tell a missing page from an empty one.
	if resp.StatusCode >= 400 {
		next := afterFailure
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
			next = nothingThere
		}
		return "", fmt.Errorf("%s returned %s. The body it sent:\n\n%s%s",
			url, resp.Status, truncate(bodyText(resp, string(b)), 2000), next)
	}

	if isProofOfWork(b) {
		return "", fmt.Errorf("%s served a bot check (proof of work) instead of the page. Nothing "+
			"here answers or evades one: find the information somewhere else, such as the site's "+
			"public API if it has one, or ask the user to open the page.", url)
	}
	if kind := sniff.Binary(b); kind != "" && !isDocument(resp) {
		return "", notText(url, kind, len(b))
	}

	body := string(b)
	out := bodyText(resp, body)
	if a.Links && isDocument(resp) {
		// Resolved against where the redirects ended, as a browser would.
		out = web.ToTextWithLinks(body, resp.Request.URL)
	}
	// Only a document can be waiting on scripts; a JSON body is the answer.
	if isDocument(resp) && NeedsScripts(body, out) {
		out += tryBrowse
	}
	return truncate(out, limit), nil
}

// isProofOfWork reports a bot check that makes the browser compute its way in.
// It is served as a success, and its text asks for cookies, so unrecognised it
// read as the page. The name is the one its script gives its own cookie probe.
func isProofOfWork(b []byte) bool {
	return bytes.Contains(b, []byte("__identity_pow_"))
}

// notText is the answer for a body that is not text: what it is, and how to
// read it. A PDF returned as text is tens of thousands of characters of bytes.
func notText(url, kind string, size int) error {
	how := "save it to a file with bash (curl -L -o FILE URL) and work on it there"
	if kind == "application/pdf" {
		how = "save it with bash (curl -L -o page.pdf URL), then pdftotext -layout page.pdf -"
	}
	return fmt.Errorf("%s is %s (%d bytes), not text; %s", url, kind, size, how)
}

// bodyText flattens a document and leaves anything else exactly as it arrived:
// the point of fetching an API is the bytes it returned.
func bodyText(resp *http.Response, body string) string {
	if !isDocument(resp) {
		return body
	}
	return web.ToText(body)
}

func isDocument(resp *http.Response) bool {
	return strings.Contains(resp.Header.Get("Content-Type"), "html")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + fmt.Sprintf("\n\n[web_fetch] …truncated at %d characters]", n)
}
