package middleware

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// Clientes sem requisições há mais tempo que isso são esquecidos, para
	// o mapa não crescer para sempre.
	clientIdleTTL = 10 * time.Minute
	sweepInterval = time.Minute
)

// RateLimiter limita requisições por endereço IP (algoritmo token bucket):
// cada IP pode fazer até "burst" requisições seguidas e depois uma a cada
// "every". Usado no login e no cadastro contra tentativas de força bruta.
//
// O IP vem da conexão (RemoteAddr), não de headers como X-Forwarded-For,
// que o cliente pode falsificar. Atrás de um proxy reverso, todas as
// requisições chegariam com o IP do proxy; nesse caso o limite deve ser
// feito no próprio proxy.
type RateLimiter struct {
	every time.Duration
	burst int

	mu        sync.Mutex
	clients   map[string]*client
	lastSweep time.Time
	now       func() time.Time // substituível nos testes
}

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func NewRateLimiter(every time.Duration, burst int) *RateLimiter {
	return &RateLimiter{
		every:   every,
		burst:   burst,
		clients: map[string]*client{},
		now:     time.Now,
	}
}

// Middleware responde 429 Too Many Requests quando o IP passa do limite.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	retryAfter := strconv.Itoa(int(math.Ceil(rl.every.Seconds())))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.allow(clientIP(r)) {
			w.Header().Set("Retry-After", retryAfter)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"too many requests, try again later"}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	if now.Sub(rl.lastSweep) > sweepInterval {
		for key, c := range rl.clients {
			if now.Sub(c.lastSeen) > clientIdleTTL {
				delete(rl.clients, key)
			}
		}
		rl.lastSweep = now
	}

	c, ok := rl.clients[ip]
	if !ok {
		c = &client{limiter: rate.NewLimiter(rate.Every(rl.every), rl.burst)}
		rl.clients[ip] = c
	}
	c.lastSeen = now
	return c.limiter.AllowN(now, 1)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
