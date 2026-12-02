package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JonasPf/agent-plugins/internal/servetest"
)

func TestFetchingAsAHostCallsIt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html><body><h1>Valves</h1><p>The valve is on the left.</p></body></html>"))
		case "/api":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"valve": "left"}`))
		case "/shell":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><body><div id="root"></div><script src="app.js"></script></body></html>`))
		case "/refused":
			w.WriteHeader(403)
		case "/shop/links":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><body><p><a class="t" href="item?id=1&amp;copy=2">A <b>valve</b></a></p>` +
				`<p><a href='https://example.com/x'>Elsewhere</a></p><p><a href="#top">Top</a></p>` +
				`<p><a href="javascript:go()">Run</a></p><script>var a = '<a href="/no">no</a>'</script></body></html>`))
		default:
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(404)
			w.Write([]byte("<p>No such page here.</p>"))
		}
	}))
	defer srv.Close()
	cs := servetest.Client(t, manifest, tools, runs)
	fetch := func(url string) servetest.Result {
		args, _ := json.Marshal(map[string]string{"url": url})
		return servetest.Call(t, cs, "web_fetch", string(args))
	}

	if res := fetch(srv.URL + "/page"); res.Error || res.Text != "Valves\nThe valve is on the left." {
		t.Errorf("a page = %+v", res)
	}
	if res := fetch(srv.URL + "/api"); res.Error || res.Text != `{"valve": "left"}` {
		t.Errorf("a JSON body = %+v, want it verbatim", res)
	}
	if res := fetch(srv.URL + "/shell"); res.Error || !strings.Contains(res.Text, "Call web_browse on the same URL") {
		t.Errorf("a page its scripts write = %+v, want it to name web_browse", res)
	}
	if res := fetch(srv.URL + "/gone"); !res.Error || !strings.Contains(res.Text, "404") ||
		!strings.Contains(res.Text, "No such page here.") {
		t.Errorf("a missing page = %+v, want the status, the body, and what to try next", res)
	}
	// A browser gets the same answer for an address with nothing at it, so the
	// advice is to find the right address.
	if res := fetch(srv.URL + "/gone"); strings.Contains(res.Text, "may still reach it") ||
		!strings.Contains(res.Text, "links") {
		t.Errorf("a missing page = %+v, want no offer of a browser, and how to find the address", res)
	}
	if res := fetch("http://no-such-host.invalid/"); !res.Error || strings.Contains(res.Text, "may still reach it") {
		t.Errorf("a name that does not resolve = %+v, want no offer of a browser", res)
	}
	if res := fetch(srv.URL + "/refused"); !res.Error || !strings.Contains(res.Text, "web_browse on the same URL") {
		t.Errorf("a refusal = %+v, want it to name web_browse", res)
	}
	linked := func(args string) servetest.Result { return servetest.Call(t, cs, "web_fetch", args) }
	if res := fetch(srv.URL + "/shop/links"); res.Error || strings.Contains(res.Text, "item?id=1") {
		t.Errorf("links were given unasked: %+v", res)
	}
	want := "A valve [" + srv.URL + "/shop/item?id=1&copy=2]\nElsewhere [https://example.com/x]\nTop\nRun"
	if res := linked(`{"url":"` + srv.URL + `/shop/links","links":true}`); res.Error || res.Text != want {
		t.Errorf("with links = %q, want %q", res.Text, want)
	}
	if res := fetch(" "); !res.Error || res.Text != "url is required" {
		t.Errorf("no url = %+v", res)
	}
}
