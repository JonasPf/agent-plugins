// Package sniff tells bytes that are text from bytes that are not, so that a
// tool never answers with an image or a PDF as if it were something to read.
package sniff

import (
	"bytes"
	"net/http"
	"strings"
)

// window is how far into the bytes a NUL is looked for.
const window = 8192

// Binary returns the media type of b if it is not text, and "" if it is. Text
// in an encoding other than UTF-8 is still text: only a recognised binary
// format, or a NUL, says otherwise.
func Binary(b []byte) string {
	kind, _, _ := strings.Cut(http.DetectContentType(b), ";")
	major, _, _ := strings.Cut(kind, "/")
	switch {
	case major == "image" || major == "audio" || major == "video" || major == "font",
		kind == "application/pdf", kind == "application/zip", kind == "application/x-gzip":
		return kind
	case bytes.IndexByte(b[:min(len(b), window)], 0) >= 0:
		return "application/octet-stream"
	}
	return ""
}
