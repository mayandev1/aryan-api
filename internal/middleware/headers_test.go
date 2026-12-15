package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeaders(t *testing.T) {
	h := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))

	for _, path := range []string{"/customers", "/swagger/index.html"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			want := map[string]string{
				"X-Content-Type-Options": "nosniff",
				"X-Frame-Options":        "DENY",
				"Referrer-Policy":        "no-referrer",
				"Cache-Control":          "no-store",
			}
			for k, v := range want {
				if got := rec.Header().Get(k); got != v {
					t.Errorf("%s = %q, want %q", k, got, v)
				}
			}

			csp := rec.Header().Get("Content-Security-Policy")
			if path == "/customers" && csp == "" {
				t.Error("API responses must have a Content-Security-Policy")
			}
			if path != "/customers" && csp != "" {
				t.Error("Swagger UI must not get the strict CSP (it needs scripts)")
			}
		})
	}
}
