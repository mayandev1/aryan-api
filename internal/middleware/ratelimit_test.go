package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// clock é um relógio controlado pelo teste, para não depender de sleep.
type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestLimiter(every time.Duration, burst int) (*RateLimiter, *clock) {
	c := &clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	rl := NewRateLimiter(every, burst)
	rl.now = c.now
	return rl, c
}

func request(t *testing.T, h http.Handler, remoteAddr string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRateLimiter(t *testing.T) {
	rl, clk := newTestLimiter(12*time.Second, 5)
	h := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// As 5 primeiras passam, a 6ª é bloqueada.
	for i := 1; i <= 5; i++ {
		if rec := request(t, h, "10.0.0.1:5000"); rec.Code != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i, rec.Code)
		}
	}
	rec := request(t, h, "10.0.0.1:5001") // outra porta, mesmo IP
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("6th request: status = %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "12" {
		t.Errorf("Retry-After = %q, want 12", got)
	}

	// Outro IP não é afetado.
	if rec := request(t, h, "10.0.0.2:5000"); rec.Code != http.StatusOK {
		t.Errorf("other IP: status = %d, want 200", rec.Code)
	}

	// Depois de 12s, libera mais uma.
	clk.advance(12 * time.Second)
	if rec := request(t, h, "10.0.0.1:5000"); rec.Code != http.StatusOK {
		t.Errorf("after 12s: status = %d, want 200", rec.Code)
	}
	if rec := request(t, h, "10.0.0.1:5000"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("right after: status = %d, want 429", rec.Code)
	}
}

func TestRateLimiterForgetsIdleClients(t *testing.T) {
	rl, clk := newTestLimiter(time.Second, 1)
	rl.allow("10.0.0.1")
	rl.allow("10.0.0.2")

	clk.advance(clientIdleTTL + 2*sweepInterval)
	rl.allow("10.0.0.3") // dispara a limpeza

	if n := len(rl.clients); n != 1 {
		t.Errorf("clients in memory = %d, want 1 (idle ones removed)", n)
	}
}
