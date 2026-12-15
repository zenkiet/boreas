package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func gzipBytes(t *testing.T, raw string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := io.WriteString(zw, raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	const indexHTML = "<!doctype html><html><body>index</body></html>"
	return handler(fstest.MapFS{
		".gitkeep":           {},
		"index.html":         {Data: []byte(indexHTML)},
		"index.html.gz":      {Data: gzipBytes(t, indexHTML)},
		"index.html.br":      {Data: []byte("fake-brotli-index")},
		"200.html":           {Data: []byte("<!doctype html><html><body>shell</body></html>")},
		"robots.txt":         {Data: []byte("User-agent: *\n")},
		"llms.txt":           {Data: []byte("# Boreas\n")},
		"_app/version.json":  {Data: []byte(`{"version":"1"}`)},
		"legal/privacy.html": {Data: []byte("<!doctype html><html><body>privacy</body></html>")},
	})
}

func TestHandlerServesFilesAndFallsBackToShell(t *testing.T) {
	h := testHandler(t)
	for path, contentType := range map[string]string{
		"/":                        "text/html",
		"/robots.txt":              "text/plain",
		"/_app/version.json":       "application/json",
		"/blogic-view/pos-express": "text/html",
		"/legal/privacy":           "text/html",
	} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if got := rr.Header().Get("Content-Type"); rr.Code != http.StatusOK || !strings.HasPrefix(got, contentType) {
			t.Fatalf("%s: status=%d type=%q, want 200 %s", path, rr.Code, got, contentType)
		}
	}
}

func TestHandlerServesThePrerenderedLegalPages(t *testing.T) {
	if _, err := fs.Stat(files, "public/index.html"); err != nil {
		t.Skip("embedded frontend not built (run 'make frontend')")
	}
	for path, want := range map[string]string{
		"/legal/privacy": "Bora&#39;s voice",
		"/legal/help":    "Connecting to a server",
	} {
		rr := httptest.NewRecorder()
		Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), want) {
			t.Fatalf("%s: status=%d, want the prerendered page, not the shell (run 'make frontend')", path, rr.Code)
		}
	}
}

func TestHandlerRevalidatesFilesByETag(t *testing.T) {
	h := testHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	etag := rr.Header().Get("ETag")
	if etag == "" || rr.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("headers = %v, want an ETag and no-cache", rr.Header())
	}
	request := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	request.Header.Set("If-None-Match", etag)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, request)
	if rr.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want 304 for an unchanged file", rr.Code)
	}
}

func TestHandlerServesPrecompressedFiles(t *testing.T) {
	h := testHandler(t)
	for accept, want := range map[string]string{"gzip, deflate, br, zstd": "br", "gzip": "gzip", "": ""} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Accept-Encoding", accept)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, request)
		header := rr.Header()
		if header.Get("Content-Encoding") != want || !strings.HasPrefix(header.Get("Content-Type"), "text/html") || header.Get("Vary") != "Accept-Encoding" {
			t.Fatalf("Accept-Encoding %q: headers = %v, want %q", accept, header, want)
		}
		if want == "gzip" {
			body, err := gzip.NewReader(rr.Body)
			if err != nil {
				t.Fatal(err)
			}
			if html, _ := io.ReadAll(body); !strings.HasPrefix(string(html), "<!doctype html>") {
				t.Fatalf("gzip body = %.40q, want the page", html)
			}
		}
	}
}

func TestHandlerAnswersMissingFilesWith404(t *testing.T) {
	h := testHandler(t)
	for path, want := range map[string]int{
		"/favicon.ico": http.StatusNotFound, "/.well-known/ai-catalog.json": http.StatusNotFound,
		"/.gitkeep": http.StatusNotFound, "/index.html.br": http.StatusNotFound, "/index.html.gz": http.StatusNotFound,
		"/llms.txt": http.StatusOK, "/portal/v1.2": http.StatusOK,
	} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != want {
			t.Fatalf("%s = %d, want %d", path, rr.Code, want)
		}
	}
}

func TestSupportServesTheLoaderWithTheInbox(t *testing.T) {
	get := func(h http.Handler, etag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/_boreas/support.js", nil)
		r.Header.Set("If-None-Match", etag)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, r)
		return rr
	}
	if rr := get(Support(SupportConfig{}), ""); rr.Code != http.StatusOK || rr.Body.Len() != 0 {
		t.Fatalf("without an inbox: status=%d body=%q, want an empty script", rr.Code, rr.Body)
	}

	h := Support(SupportConfig{BaseURL: "https://desk.example", InboxID: "inbox-1"})
	rr := get(h, "")
	body := rr.Body.String()
	if rr.Code != http.StatusOK || !strings.HasPrefix(rr.Header().Get("Content-Type"), "text/javascript") ||
		!strings.HasPrefix(body, `self.LibredeskSettings={"baseURL":"https://desk.example","inboxID":"inbox-1"};`) ||
		!strings.Contains(body, "/widget.js") {
		t.Fatalf("status=%d body=%q", rr.Code, body)
	}
	if again := get(h, rr.Header().Get("ETag")); again.Code != http.StatusNotModified {
		t.Fatalf("revalidation status = %d, want 304", again.Code)
	}
}
