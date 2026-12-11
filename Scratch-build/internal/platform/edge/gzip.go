package edge

import (
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// gzipMinSize is the smallest body worth compressing.
const gzipMinSize = 1024

// gzipPool recycles gzip writers across requests.
var gzipPool = sync.Pool{
	New: func() any {
		zw, err := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
		if err != nil {
			return gzip.NewWriter(io.Discard)
		}
		return zw
	},
}

// gzipHandler compresses eligible responses when the client accepts gzip.
// The first gzipMinSize bytes are buffered so small or incompressible
// responses are written through untouched.
func gzipHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead || isWebSocket(r) || !acceptsGzip(r) {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
			buf:            make([]byte, 0, gzipMinSize),
		}
		next.ServeHTTP(gw, r)
		gw.finish()
	})
}

// gzipWriter defers the compression decision until the first flush,
// buffer overflow or the end of the response.
type gzipWriter struct {
	http.ResponseWriter
	buf      []byte
	status   int
	wroteHdr bool
	hdrSent  bool
	decided  bool
	gz       *gzip.Writer
}

func (g *gzipWriter) Unwrap() http.ResponseWriter { return g.ResponseWriter }

func (g *gzipWriter) WriteHeader(status int) {
	if g.wroteHdr {
		return
	}
	g.wroteHdr = true
	g.status = status
}

func (g *gzipWriter) Write(p []byte) (int, error) {
	if !g.wroteHdr {
		g.WriteHeader(http.StatusOK)
	}
	if g.gz != nil {
		return g.gz.Write(p)
	}
	if g.decided {
		return g.ResponseWriter.Write(p)
	}
	g.buf = append(g.buf, p...)
	if len(g.buf) > gzipMinSize {
		g.decide()
	}
	return len(p), nil
}

// Flush implements http.Flusher; it forces the compression decision.
func (g *gzipWriter) Flush() {
	if !g.wroteHdr {
		g.WriteHeader(http.StatusOK)
	}
	g.decide()
	if g.gz != nil {
		_ = g.gz.Flush()
	}
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// finish commits the pending buffer and releases the pooled gzip writer.
func (g *gzipWriter) finish() {
	if !g.wroteHdr {
		g.WriteHeader(http.StatusOK)
	}
	g.decide()
	if g.gz != nil {
		_ = g.gz.Close()
		gzipPool.Put(g.gz)
		g.gz = nil
	}
}

// decide commits to compressed or plain output exactly once.
func (g *gzipWriter) decide() {
	if g.decided {
		return
	}
	g.decided = true
	if !g.compressible() {
		g.sendHeader()
		if len(g.buf) > 0 {
			_, _ = g.ResponseWriter.Write(g.buf)
		}
		g.buf = nil
		return
	}
	h := g.Header()
	h.Set("Content-Encoding", "gzip")
	addVaryHeader(h, "Accept-Encoding")
	h.Del("Content-Length")
	g.sendHeader()
	zw := gzipPool.Get().(*gzip.Writer)
	zw.Reset(g.ResponseWriter)
	g.gz = zw
	if len(g.buf) > 0 {
		_, _ = zw.Write(g.buf)
	}
	g.buf = nil
}

// compressible reports whether the buffered response should be gzipped.
func (g *gzipWriter) compressible() bool {
	if g.status < 200 || g.status == http.StatusNoContent || g.status == http.StatusNotModified {
		return false
	}
	if len(g.buf) < gzipMinSize {
		return false
	}
	h := g.Header()
	if h.Get("Content-Encoding") != "" {
		return false
	}
	ct := h.Get("Content-Type")
	return strings.HasPrefix(ct, "application/json") || strings.HasPrefix(ct, "text/")
}

func (g *gzipWriter) sendHeader() {
	if g.hdrSent {
		return
	}
	g.hdrSent = true
	g.ResponseWriter.WriteHeader(g.status)
}

// acceptsGzip reports whether Accept-Encoding lists gzip with a non-zero q.
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		enc, params, _ := strings.Cut(part, ";")
		enc = strings.ToLower(strings.TrimSpace(enc))
		if enc != "gzip" && enc != "x-gzip" {
			continue
		}
		q := 1.0
		if params != "" {
			if k, v, ok := strings.Cut(params, "="); ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
					q = f
				}
			}
		}
		return q > 0
	}
	return false
}

// addVaryHeader adds token to Vary unless already present.
func addVaryHeader(h http.Header, token string) {
	for _, v := range h.Values("Vary") {
		for _, f := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(f), token) {
				return
			}
		}
	}
	h.Add("Vary", token)
}
