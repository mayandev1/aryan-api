# ARYAN API

RESTful API for customer and order management built with Go and PostgreSQL.

API REST para gerenciamento de clientes e pedidos, com autenticação JWT, regras de negócio para o ciclo de vida dos pedidos e documentação interativa (Swagger).

## Sumário

- [Funcionalidades](#funcionalidades)
- [Tecnologias](#tecnologias)
- [Arquitetura](#arquitetura)
- [Como rodar](#como-rodar)
- [Documentação interativa (Swagger)](#documentação-interativa-swagger)
- [Endpoints](#endpoints)
- [Setores e permissões](#setores-e-permissões)
- [Regras de negócio](#regras-de-negócio)
- [Exemplos com curl](#exemplos-com-curl)
- [Testes](#testes)
- [Segurança](#segurança)
- [Variáveis de ambiente](#variáveis-de-ambiente)
- [Licença](#licença)

## Funcionalidades

- **Clientes:** cadastrar, listar (com paginação), consultar, atualizar e excluir. O e-mail é validado e não pode se repetir, sem diferenciar maiúsculas de minúsculas.
- **Pedidos:** criar, listar, consultar, listar por cliente, atualizar, mudar o status e cancelar.
- **Status dos pedidos:** `PENDING`, `CONFIRMED`, `PROCESSING`, `SHIPPED`, `DELIVERED` e `CANCELLED`, com as transições validadas na camada Service.
- **Autenticação:** cadastro de usuários, login com JWT e senhas guardadas com bcrypt. Todas as rotas de clientes e pedidos exigem token.
- **Permissões por setor:** cada usuário pertence a um setor (`ADMIN`, `SALES`, `LOGISTICS` ou `FINANCE`), que define quais endpoints ele pode chamar.
- **Valores monetários exatos:** `total_amount` é `NUMERIC(12,2)` no banco e trafega sem passar por `float`, então `0.1` continua `0.1`.
- **Concorrência segura:** mudanças de status simultâneas no mesmo pedido não se sobrepõem.

## Tecnologias

| Uso | Biblioteca |
|---|---|
| Linguagem | Go 1.27 |
| Banco de dados | PostgreSQL 16 com [pgx](https://github.com/jackc/pgx) |
| Roteador HTTP | [chi](https://github.com/go-chi/chi) |
| Autenticação | [golang-jwt](https://github.com/golang-jwt/jwt) + bcrypt ([x/crypto](https://pkg.go.dev/golang.org/x/crypto/bcrypt)) |
| Limite de requisições | [x/time/rate](https://pkg.go.dev/golang.org/x/time/rate) |
| Migrations | [golang-migrate](https://github.com/golang-migrate/migrate) (CLI) |
| Documentação | [swag](https://github.com/swaggo/swag) + [http-swagger](https://github.com/swaggo/http-swagger) |
| Configuração | [godotenv](https://github.com/joho/godotenv) |
| Testes | pacote `testing` nativo do Go |

## Arquitetura

Cada requisição passa pelas camadas abaixo. Cada camada só conhece a camada imediatamente abaixo dela.

```
HTTP ─▶ middleware ─▶ handler ─▶ service ─▶ repository ─▶ PostgreSQL
        (auth, rate     (JSON,     (regras de   (SQL com
         limit, headers) status)    negócio)     parâmetros)
```

```
aryan-api/
├── cmd/api/main.go          ponto de entrada: monta as camadas e sobe o servidor
├── internal/
│   ├── config/              leitura e validação das variáveis de ambiente
│   ├── database/            pool de conexões com o PostgreSQL
│   ├── model/               entidades, status e erros de domínio
│   ├── repository/          acesso a dados (SQL parametrizado)
│   ├── service/             regras de negócio e validações
│   ├── handler/             camada HTTP: JSON de entrada e saída, códigos de status
│   ├── middleware/          JWT, rate limit e cabeçalhos de segurança
│   └── routes/              registro das rotas e do Swagger
├── migrations/              migrations SQL (up/down)
├── docs/                    especificação OpenAPI gerada pelo swag
├── tests/                   testes de integração (API completa + banco real)
└── .env.example             modelo das variáveis de ambiente
```

## Como rodar

### Pré-requisitos

- [Go](https://go.dev/dl/) 1.27 ou superior
- PostgreSQL 16
- CLI do golang-migrate, apenas com o driver do PostgreSQL:

  ```bash
  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
  ```

### 1. Clonar

```bash
git clone https://github.com/mayandev1/aryan-api.git
cd aryan-api
```

### 2. Criar o usuário e o banco no PostgreSQL

O usuário `aryan` não é superusuário: a API usa só as permissões que precisa.

```bash
sudo -u postgres createuser --pwprompt aryan
sudo -u postgres createdb --owner=aryan aryan_db
```

### 3. Configurar o `.env`

```bash
cp .env.example .env
chmod 600 .env
```

Edite o `.env`:

- **`DATABASE_URL`:** troque `CHANGE_ME` pela senha do usuário `aryan`. Se a senha tiver `@ : / ? # %`, use URL encoding (por exemplo, `@` vira `%40` e `#` vira `%23`).
- **`JWT_SECRET`:** use um valor aleatório com pelo menos 32 caracteres. Para gerar um:

  ```bash
  openssl rand -base64 48
  ```

### 4. Aplicar as migrations

```bash
migrate -path migrations -database "$(grep ^DATABASE_URL .env | cut -d= -f2-)" up
```

Isso cria as tabelas `users`, `customers` e `orders`. Para desfazer a última migration, troque `up` por `down 1`.

### 5. Subir a API

```bash
go run ./cmd/api
```

A API sobe em `http://localhost:8080`. Para conferir:

```bash
curl http://localhost:8080/health
```

## Documentação interativa (Swagger)

Com a API rodando, abra **http://localhost:8080/swagger**.

- Todos os endpoints já vêm com o **Try it out** ativado: basta clicar em **Execute**.
- Os exemplos de cadastro e login já vêm preenchidos.
- Depois de um login bem-sucedido, o token é aplicado **automaticamente** a todos os endpoints protegidos (os cadeados ficam fechados) e continua valendo se a página for recarregada.

O Swagger só fica disponível com `APP_ENV=development`, que é o padrão.

Ao alterar as anotações dos handlers, regenere a especificação com:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs --parseInternal
```

## Endpoints

🔓 = público · 🔒 = exige `Authorization: Bearer <token>`. A coluna **Setores** diz quem pode chamar cada rota; os demais recebem `403`.

| | Método | Rota | Descrição | Setores |
|---|---|---|---|---|
| 🔓 | GET | `/health` | Saúde da API e do banco | — |
| 🔓* | POST | `/auth/register` | Cadastra um usuário | ADMIN* |
| 🔓 | POST | `/auth/login` | Faz login e devolve o token JWT | — |
| 🔒 | GET | `/auth/me` | Dados do usuário logado, inclusive o setor | todos |
| 🔒 | GET | `/customers?limit=&offset=` | Lista clientes (padrão 20, máximo 100) | todos |
| 🔒 | GET | `/customers/{id}` | Consulta um cliente | todos |
| 🔒 | GET | `/customers/{id}/orders` | Lista os pedidos de um cliente | todos |
| 🔒 | POST | `/customers` | Cria um cliente | ADMIN, SALES |
| 🔒 | PUT | `/customers/{id}` | Atualiza um cliente | ADMIN, SALES |
| 🔒 | DELETE | `/customers/{id}` | Exclui um cliente sem pedidos | ADMIN, SALES |
| 🔒 | GET | `/orders?limit=&offset=` | Lista pedidos | todos |
| 🔒 | GET | `/orders/{id}` | Consulta um pedido | todos |
| 🔒 | POST | `/orders` | Cria um pedido (status `PENDING`) | ADMIN, SALES |
| 🔒 | PUT | `/orders/{id}` | Atualiza descrição e valor (só em `PENDING`) | ADMIN, SALES |
| 🔒 | PATCH | `/orders/{id}/status` | Muda o status | depende do status** |
| 🔒 | POST | `/orders/{id}/cancel` | Cancela o pedido | ADMIN, SALES |
| 🔒 | GET | `/users?limit=&offset=` | Lista usuários | ADMIN |
| 🔒 | PATCH | `/users/{id}/role` | Muda o setor de um usuário | ADMIN |

\* Sem token, o cadastro só funciona para o **primeiro usuário** do sistema, que é sempre `ADMIN`. Depois disso, só um `ADMIN` cadastra usuários e escolhe o setor de cada um.

\*\* Veja [Setores e permissões](#setores-e-permissões).

### Formato dos erros

Todos os erros seguem o mesmo formato:

```json
{ "error": "validation failed", "fields": { "email": "must be a valid email address" } }
```

| Status | Quando |
|---|---|
| 400 | JSON malformado, campo desconhecido, ID que não é UUID, paginação inválida |
| 401 | Sem token, token inválido ou expirado, credenciais erradas |
| 403 | O setor do usuário não permite a ação |
| 404 | Recurso não encontrado |
| 409 | E-mail duplicado, transição de status proibida, pedido não editável, cliente com pedidos, rebaixar o último `ADMIN` |
| 422 | Validação falhou (o campo `fields` diz o motivo de cada campo) ou cliente do pedido inexistente |
| 429 | Limite de tentativas de login ou cadastro excedido (veja o cabeçalho `Retry-After`) |

## Setores e permissões

| Setor | O que faz |
|---|---|
| `ADMIN` | Tudo, inclusive cadastrar usuários e mudar o setor deles |
| `SALES` (Vendas) | Cria e edita clientes e pedidos; confirma e cancela pedidos |
| `LOGISTICS` (Logística) | Consulta tudo e cuida da entrega: `PROCESSING`, `SHIPPED` e `DELIVERED` |
| `FINANCE` (Financeiro) | Somente leitura de clientes e pedidos |

Quem pode levar um pedido a cada status:

| Novo status | Setores |
|---|---|
| `CONFIRMED`, `CANCELLED` | ADMIN, SALES |
| `PROCESSING`, `SHIPPED`, `DELIVERED` | ADMIN, LOGISTICS |

- **A mudança de setor vale na hora.** O token guarda só o ID do usuário; o setor é lido do banco a cada requisição. Um usuário rebaixado perde o acesso na requisição seguinte, sem precisar esperar o token expirar.
- **O sistema nunca fica sem `ADMIN`.** Rebaixar o último `ADMIN` é recusado com `409`, mesmo se dois `ADMIN`s tentarem rebaixar um ao outro ao mesmo tempo.
- **Quem já tinha usuários antes desta funcionalidade:** a migration `000004` transforma o usuário mais antigo em `ADMIN` e os demais em `FINANCE` (somente leitura). Depois, o `ADMIN` ajusta o setor de cada um com `PATCH /users/{id}/role`.

## Regras de negócio

### Ciclo de vida do pedido

```
PENDING ──▶ CONFIRMED ──▶ PROCESSING ──▶ SHIPPED ──▶ DELIVERED
   │            │              │
   └────────────┴──────────────┴──────▶ CANCELLED
```

- Um pedido pode ser cancelado até ser enviado (`SHIPPED`).
- `DELIVERED` e `CANCELLED` são estados finais.
- Não é possível pular etapas: de `PENDING` para `SHIPPED`, por exemplo, a resposta é `409`.
- Descrição e valor só podem ser editados enquanto o pedido está em `PENDING`.

### Clientes

- Um cliente com pedidos **não pode ser excluído** (`409`), o que preserva o histórico. No banco, isso é garantido por `ON DELETE RESTRICT`.
- O e-mail é guardado em minúsculas e é único: `Ana@x.com` e `ana@x.com` contam como o mesmo e-mail.

### Valores

- `total_amount` aceita até 10 dígitos inteiros e 2 casas decimais. Não aceita valor negativo nem notação científica.

## Exemplos com curl

```bash
# Cadastrar o primeiro usuário (não precisa de token)
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Maria","email":"maria@example.com","password":"senha-forte-123"}'

# Fazer login e guardar o token (o primeiro usuário é ADMIN)
TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"maria@example.com","password":"senha-forte-123"}' \
  | sed -E 's/.*"access_token":"([^"]+)".*/\1/')

# Criar um cliente
curl -X POST http://localhost:8080/customers \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"Ana Souza","email":"ana@example.com","phone":"+55 11 91234-5678"}'

# Criar um pedido (troque CUSTOMER_ID pelo id retornado acima)
curl -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"customer_id":"CUSTOMER_ID","description":"Notebook","total_amount":3499.90}'

# Confirmar o pedido (troque ORDER_ID)
curl -X PATCH http://localhost:8080/orders/ORDER_ID/status \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"status":"CONFIRMED"}'

# Cadastrar alguém da logística (só ADMIN)
curl -X POST http://localhost:8080/auth/register \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"João","email":"joao@example.com","password":"senha-forte-456","role":"LOGISTICS"}'
```

## Testes

```bash
go test ./...          # todos os testes
go test -race ./...    # com o detector de condições de corrida
go test ./tests/...    # só os testes de integração
```

- **Unitários** (`internal/...`): testam services, handlers, middlewares e configuração, usando repositórios falsos em memória. Não precisam de banco.
- **Integração** (`tests/`): sobem a API completa contra um PostgreSQL real e cobrem o ciclo de vida dos pedidos, a precisão dos valores, a matriz de permissões de cada setor e requisições concorrentes.

Os testes de integração usam um banco **separado**, porque o schema dele é apagado e recriado a cada execução:

```bash
sudo -u postgres createdb --owner=aryan aryan_db_test
```

Eles se conectam usando a `DATABASE_URL` do `.env`, com `_test` acrescentado ao nome do banco (ou a `TEST_DATABASE_URL`, se definida). Por segurança, se recusam a rodar em qualquer banco cujo nome não termine em `_test`. Sem esse banco, eles são pulados e os demais testes continuam rodando.

## Segurança

- Senhas guardadas com **bcrypt**, entre 8 e 72 bytes.
- **JWT HS256** com validação de algoritmo, emissor e expiração; tokens com `alg=none` ou outros algoritmos são recusados.
- **Login sem vazamento de informação:** a mesma resposta e o mesmo tempo para e-mail inexistente e para senha errada.
- **Cadastro fechado:** depois do primeiro usuário, só um `ADMIN` cadastra outros. O cadastro inicial roda numa transação com lock, então requisições simultâneas não criam dois "primeiros usuários".
- **Permissões por setor**, checadas em toda rota privada, com o setor lido do banco a cada requisição: o token de um usuário rebaixado ou removido perde o acesso na hora.
- **Rate limit** no login e no cadastro: 5 tentativas seguidas por IP, depois 1 a cada 12 segundos.
- **SQL sempre parametrizado**, sem concatenar valores nas consultas.
- **Corpo das requisições limitado a 1 MiB**; campos desconhecidos são recusados; timeouts no servidor HTTP.
- **Erros sem detalhes internos:** erros inesperados respondem `500` com uma mensagem genérica, e o detalhe vai só para o log.
- **Cabeçalhos de segurança:** `nosniff`, `X-Frame-Options`, `Cache-Control: no-store` e uma CSP restritiva.
- **Configuração segura por padrão:** a API escuta só em `127.0.0.1`, e em produção o Swagger fica desligado.

### Para produção

- Use `APP_ENV=production` e coloque a API atrás de um proxy com **HTTPS**.
- Use `sslmode=require` (ou `verify-full`) na `DATABASE_URL`.
- Prefira um `JWT_EXPIRES_IN` curto (por exemplo, `1h`): tokens não podem ser revogados antes de expirar.
- Atrás de um proxy, o rate limit por IP enxerga só o IP do proxy. Nesse caso, configure o limite no próprio proxy.
- Os setores controlam **o que** cada usuário pode fazer, não **quais registros** ele vê: todos os setores consultam todos os clientes e pedidos (modelo de sistema interno).

## Variáveis de ambiente

| Variável | Padrão | Descrição |
|---|---|---|
| `APP_ENV` | `development` | `development` ou `production` (em produção, o Swagger fica desligado) |
| `APP_HOST` | `127.0.0.1` | Endereço em que a API escuta (`0.0.0.0` em contêineres) |
| `APP_PORT` | `8080` | Porta HTTP |
| `DATABASE_URL` | — | Conexão com o PostgreSQL (**obrigatória**) |
| `JWT_SECRET` | — | Segredo dos tokens, com 32 caracteres ou mais (**obrigatório**) |
| `JWT_EXPIRES_IN` | `24h` | Validade do token (`15m`, `1h`, `24h`...) |
| `TEST_DATABASE_URL` | `DATABASE_URL` + `_test` | Banco dos testes de integração |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](LICENSE).
