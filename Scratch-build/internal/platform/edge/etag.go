package edge

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"strings"
)

// etagBufferLimit caps how much of a response body is buffered for hashing.
// Anything larger is streamed straight through without an ETag.
const etagBufferLimit = 2 << 20 // 2 MiB

// etagWriter buffers a response body until it either completes or grows past
// etagBufferLimit, after which previously buffered bytes are flushed and the
// remainder is streamed unchanged.
type etagWriter struct {
	http.ResponseWriter
	status   int
	buf      bytes.Buffer
	overflow bool // true once buffering stopped and streaming began
	wrote    bool
}

func (w *etagWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.wrote = true
	w.status = status
}

func (w *etagWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	if w.overflow {
		return w.ResponseWriter.Write(p)
	}
	if w.buf.Len()+len(p) > etagBufferLimit {
		w.commit()
		return w.ResponseWriter.Write(p)
	}
	return w.buf.Write(p)
}

// commit emits the buffered status and body, switching to streaming mode.
func (w *etagWriter) commit() {
	if w.overflow {
		return
	}
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	w.overflow = true
	w.ResponseWriter.WriteHeader(w.status)
	if w.buf.Len() > 0 {
		_, _ = w.ResponseWriter.Write(w.buf.Bytes())
		w.buf.Reset()
	}
}

func (w *etagWriter) Flush() {
	w.commit()
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *etagWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("edge: response writer does not support hijacking")
	}
	// A hijacked connection is written to directly; drop the buffer.
	w.status = http.StatusSwitchingProtocols
	w.overflow = true
	return h.Hijack()
}

func (w *etagWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// etagHandler tags complete, small GET responses with a weak ETag and answers
// matching If-None-Match requests with 304 Not Modified.
func etagHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || isWebSocket(r) {
			next.ServeHTTP(w, r)
			return
		}

		ew := &etagWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(ew, r)

		// Oversized response: already streamed, nothing to add.
		if ew.overflow {
			return
		}

		h := w.Header()

		// Non-200 responses are replayed exactly as produced.
		if ew.status != http.StatusOK {
			w.WriteHeader(ew.status)
			if ew.buf.Len() > 0 {
				_, _ = w.Write(ew.buf.Bytes())
			}
			return
		}

		sum := sha256.Sum256(ew.buf.Bytes())
		tag := `W/"` + hex.EncodeToString(sum[:8]) + `"`

		h.Set("ETag", tag)
		if h.Get("Cache-Control") == "" {
			h.Set("Cache-Control", "private, no-cache")
		}
		addVary(h, "Cookie")

		if etagMatches(r.Header.Get("If-None-Match"), tag) {
			h.Del("Content-Type")
			h.Del("Content-Length")
			w.WriteHeader(http.StatusNotModified)
			return
		}

		// Length is recomputed by net/http; a stale value must not survive.
		h.Del("Content-Length")
		w.WriteHeader(http.StatusOK)
		if ew.buf.Len() > 0 {
			_, _ = w.Write(ew.buf.Bytes())
		}
	})
}

// etagMatches reports whether an If-None-Match header matches tag.
// The wildcard "*" and a comma-separated list of validators are supported;
// weak and strong forms compare equal per RFC 9110 for If-None-Match.
func etagMatches(header, tag string) bool {
	if header == "" {
		return false
	}
	want := strings.TrimPrefix(tag, "W/")
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "*" {
			return true
		}
		if part == tag || strings.TrimPrefix(part, "W/") == want {
			return true
		}
	}
	return false
}

// addVary appends name to the Vary header unless it is already listed.
func addVary(h http.Header, name string) {
	for _, v := range h.Values("Vary") {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part == "*" || strings.EqualFold(part, name) {
				return
			}
		}
	}
	h.Add("Vary", name)
}
