package traefik_plugin_blockreferer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const exampleRefererRegex = `^https?://(?:www\.)?example\.com\.(?:[:/]|$)`

func newTestMiddleware(t *testing.T, regex, regexAllow []string) http.Handler {
	t.Helper()

	cfg := &Config{
		Regex:      regex,
		RegexAllow: regexAllow,
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	h, err := New(context.Background(), next, cfg, "test-blockreferer")
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	return h
}

func doRequest(h http.Handler, referer string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "http://www.example.com/", nil)
	if referer != "" {
		req.Header.Set("Referer", referer)
	}

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestBlockTrailingDotReferrers(t *testing.T) {
	h := newTestMiddleware(t, []string{exampleRefererRegex}, nil)

	blocked := []string{
		"https://example.com.",
		"https://www.example.com.",
		"https://example.com./?a=b",
		"https://www.example.com./?c=d",
		"http://example.com.:8080/",
		"http://www.example.com./",
		"HTTPS://WWW.EXAMPLE.COM./", // case-insensitive
	}

	for _, referer := range blocked {
		rr := doRequest(h, referer)
		if rr.Code != http.StatusForbidden {
			t.Errorf("referer %q: expected 403, got %d", referer, rr.Code)
		}
	}
}

func TestAllowNormalReferrers(t *testing.T) {
	h := newTestMiddleware(t, []string{exampleRefererRegex}, nil)

	allowed := []string{
		"",
		"https://www.example.com/",          // no trailing dot
		"https://example.com/",              // no trailing dot
		"https://other.example.com/page",    // unrelated host
		"https://example.com.evil.com/page", // dot does not end host: NO MATCH
		"https://example.com",               // no trailing dot
		"javascript:void(0)",                // junk
	}

	for _, referer := range allowed {
		rr := doRequest(h, referer)
		if rr.Code == http.StatusForbidden {
			t.Errorf("referer %q: expected allow, got 403", referer)
		}
	}
}

// https://example.com./evil.com — the trailing-dot host, with a path that starts
// with a slash. Keep as a separate case to be explicit.
func TestTrailingDotWithSlashPath(t *testing.T) {
	h := newTestMiddleware(t, []string{exampleRefererRegex}, nil)

	rr := doRequest(h, "https://example.com./evil.com")
	if rr.Code != http.StatusForbidden {
		t.Errorf("expected 403 for https://example.com./evil.com, got %d", rr.Code)
	}
}

func TestRegexAllowBypasses(t *testing.T) {
	h := newTestMiddleware(t,
		[]string{exampleRefererRegex},
		[]string{`(?:^|/)allowed\.example\.com\.`},
	)

	rr := doRequest(h, "https://example.com./")
	if rr.Code != http.StatusForbidden {
		t.Errorf("expected 403 for blocked ref, got %d", rr.Code)
	}

	rr = doRequest(h, "https://allowed.example.com./")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for allowlisted ref, got %d", rr.Code)
	}
}

func TestInvalidRegexFails(t *testing.T) {
	_, err := New(context.Background(), nil, &Config{Regex: []string{"*"}}, "test")
	if err == nil {
		t.Fatal("expected error for invalid regex")
	}

	_, err = New(context.Background(), nil, &Config{RegexAllow: []string{"("}, Regex: []string{exampleRefererRegex}}, "test")
	if err == nil {
		t.Fatal("expected error for invalid regexAllow")
	}
}

// Real log samples from access_example.com_wiki_log (2026-12-16) — these must all 403.
func TestRealLogSamples(t *testing.T) {
	h := newTestMiddleware(t, []string{exampleRefererRegex}, nil)

	samples := []string{
		"https://example.com./?a=b",
		"https://www.example.com./?c=d",
		"https://example.com.",
		"https://www.example.com.",
	}

	for _, referer := range samples {
		rr := doRequest(h, referer)
		if rr.Code != http.StatusForbidden {
			t.Errorf("real sample %q: expected 403, got %d", referer, rr.Code)
		}
	}
}

func TestNoRefererMeansNoMatch(t *testing.T) {
	h := newTestMiddleware(t, []string{exampleRefererRegex}, nil)
	rr := doRequest(h, "")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for no referer, got %d", rr.Code)
	}
}
