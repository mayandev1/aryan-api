package routes

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// authorizeAfterLogin roda no navegador depois de cada resposta do Swagger UI.
// Quando o login dá certo, preenche o "Authorize" com "Bearer <token>", e as
// rotas protegidas passam a funcionar no "Try it out" sem copiar e colar.
//
// authorizeWithPersistOption (e não preauthorizeApiKey) também grava o token
// no navegador, para ele sobreviver a um recarregamento da página.
const authorizeAfterLogin = `(res) => {
  if (res.ok && res.url.endsWith("/auth/login") && res.obj && res.obj.access_token) {
    window.ui.authActions.authorizeWithPersistOption({
      BearerAuth: {
        name: "BearerAuth",
        schema: { type: "apiKey", in: "header", name: "Authorization" },
        value: "Bearer " + res.obj.access_token,
      },
    });
  }
  return res;
}`

// swaggerHandler serve a documentação interativa em /swagger/index.html.
func swaggerHandler() http.HandlerFunc {
	return httpSwagger.Handler(
		httpSwagger.DocExpansion("list"),       // mostra todos os endpoints abertos em lista
		httpSwagger.PersistAuthorization(true), // mantém o token ao recarregar a página
		httpSwagger.UIConfig(map[string]string{
			"tryItOutEnabled":        "true", // "Try it out" já vem ativado
			"displayRequestDuration": "true", // mostra quanto tempo cada chamada levou
			"filter":                 "true", // caixa de busca por tag
			"responseInterceptor":    authorizeAfterLogin,
		}),
	)
}
