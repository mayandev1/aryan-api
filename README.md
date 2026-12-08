# ARYAN API

RESTful API for customer and order management built with Go and PostgreSQL.

> 🚧 Em desenvolvimento.

## Tecnologias

- Go
- PostgreSQL (driver pgx)
- Chi Router
- JWT + bcrypt
- golang-migrate
- Swagger/OpenAPI

## Estrutura

```
cmd/api/              ponto de entrada da aplicação
internal/config/      leitura de variáveis de ambiente
internal/database/    conexão com o PostgreSQL
internal/model/       entidades de domínio
internal/repository/  acesso a dados (SQL)
internal/service/     regras de negócio
internal/handler/     camada HTTP
internal/middleware/  autenticação, logging etc.
internal/routes/      registro das rotas
migrations/           migrations do banco
docs/                 documentação OpenAPI
tests/                testes de integração
```

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](LICENSE).
