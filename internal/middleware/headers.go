package middleware

import (
	"net/http"
	"strings"
)

// SecurityHeaders adiciona cabeçalhos que reduzem a superfície de ataque
// quando as respostas são abertas num navegador.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Impede o navegador de "adivinhar" outro tipo de conteúdo.
		h.Set("X-Content-Type-Options", "nosniff")
		// Impede que a página seja exibida dentro de um <iframe> (clickjacking).
		h.Set("X-Frame-Options", "DENY")
		// Não envia a URL da API para outros sites.
		h.Set("Referrer-Policy", "no-referrer")
		// Respostas com tokens e dados de clientes não devem ficar em cache.
		h.Set("Cache-Control", "no-store")

		// A API só devolve JSON: nenhum script, estilo ou imagem é permitido.
		// O Swagger UI precisa de scripts e estilos próprios, então fica de fora.
		if !strings.HasPrefix(r.URL.Path, "/swagger") {
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		}

		next.ServeHTTP(w, r)
	})
}
