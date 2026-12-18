# TrueCloud — Listagem de Pedidos em Go (Clean Architecture)

Aplicação em Go que expõe simultaneamente **REST**, **gRPC** e **GraphQL** compartilhando um único `ListOrdersUseCase`, com persistência em PostgreSQL, migrações automáticas e inicialização única via `docker compose up`.

## Versão de Go e Escolhas de Arquitetura

- **Versão de Go**: `1.23` (`go 1.23.0` no `go.mod`; a imagem de build usa `golang:1.23-alpine`, então não é preciso ter Go instalado).
- **Arquitetura**: Clean Architecture com inversão de dependência explícita e interfaces pequenas definidas no pacote consumidor (`internal/usecase`).
  - `internal/entity`: entidade `Order` com invariantes de domínio e cálculo exato de `final_price = price + tax`, e o tipo `Money` (centavos em `int64`) para valores monetários.
  - `internal/usecase`: contém o único `ListOrdersUseCase` (com interface mínima `OrderLister`) e o `CreateOrderUseCase` (com interface mínima `OrderCreator`). Nenhum detalhe de HTTP, gRPC, GraphQL ou SQL entra neste pacote. Cada adaptador (REST, gRPC, GraphQL) declara a interface mínima que consome do caso de uso (`ListOrdersExecutor`, `CreateOrderExecutor`), então pode ser testado com um executor falso.
  - `internal/infra/database`: implementação PostgreSQL (`OrderRepository`) usando `pgx/v5` + migrações SQL embutidas (`embed.FS` + `golang-migrate`).
  - `internal/infra/web`: adaptador REST com `net/http` nativo do Go 1.23 (`POST /order` → `201`, `GET /order` → `200`).
  - `internal/infra/grpc`: adaptador gRPC com contrato `.proto` (`ListOrders`) e *Server Reflection* habilitado.
  - `internal/infra/graphql`: adaptador GraphQL com `gqlgen` expondo `Query.listOrders` + Playground web.
  - `cmd/ordersystem/main.go`: *Composition Root* que conecta ao banco com retry, aplica migrações (abortando o boot se alguma falhar), injeta o mesmo `ListOrdersUseCase` nos três adaptadores e inicia os servidores em goroutines com *graceful shutdown*.

### Caminho de uma consulta até o banco

```text
Cliente (REST GET /order | gRPC ListOrders | GraphQL listOrders)
   └──► Adaptador da interface (internal/infra/{web,grpc,graphql})
          └──► ListOrdersUseCase.Execute(ctx) (internal/usecase/list_orders.go)
                 └──► Interface OrderLister.FindAll(ctx) (definida em internal/usecase)
                        └──► OrderRepository.FindAll(ctx) (internal/infra/database)
                               └──► PostgreSQL (tabela orders)
```

Erros de leitura no banco são encapsulados (`%w`) e propagados do repositório até o adaptador, que traduz para HTTP `500`, gRPC `codes.Internal` ou erro GraphQL — nunca mascarando falha de banco como lista vazia.

## Inicialização, Portas e Endereços

Na raiz do repositório, execute apenas:

```bash
docker compose up
```

O Docker Compose sobe o PostgreSQL com `healthcheck` (`pg_isready -h 127.0.0.1`, via TCP), aguarda o banco aceitar conexões, aplica automaticamente as migrações pendentes (de forma idempotente, preservando dados existentes em reinicializações graças ao volume `postgres_data`) e inicia as três interfaces com valores padrão locais — sem exigir Go instalado ou `.env` manual.

| Interface | Endereço | Porta | Operações |
| :--- | :--- | :--- | :--- |
| **REST** | `http://localhost:8000` | `8000` | `POST /order` (`201`) e `GET /order` (`200`) |
| **GraphQL** | `http://localhost:8080/query` (Playground em `http://localhost:8080/`) | `8080` | `Query.listOrders` |
| **gRPC** | `localhost:50051` | `50051` | `pb.OrderService/ListOrders` |

O serviço `app` usa `pull_policy: build`, então todo `docker compose up` reconstrói a imagem (rápido, com cache) e nunca roda uma versão antiga do código.

Se alguma porta já estiver em uso na sua máquina, troque só a porta do host, sem editar arquivos:

```bash
REST_HOST_PORT=8001 GRAPHQL_HOST_PORT=8081 GRPC_HOST_PORT=50052 docker compose up
```

### Falha de migração

Se uma migração falhar, a aplicação registra `fatal: database migration failed: ...` e encerra com código 1, sem abrir nenhuma porta. Os pedidos já gravados não são afetados.

O `golang-migrate` marca a versão como `dirty`. Depois de corrigir o arquivo, a aplicação continua recusando subir (`Dirty database version N. Fix and force version.`) até que a versão seja ajustada manualmente para a última que foi aplicada com sucesso:

```bash
docker compose exec postgres psql -U postgres -d orders -c "UPDATE schema_migrations SET version = <N-1>, dirty = false"
docker compose up
```

## Campos do Pedido

Os mesmos campos e valores equivalentes são retornados nos três protocolos:

| Campo (REST / gRPC) | Campo (GraphQL) | Tipo na resposta (REST / gRPC / GraphQL) | Tipo no domínio Go / SQL | Descrição |
| :--- | :--- | :--- | :--- | :--- |
| `id` | `id` | `string` / `string` / `ID` | `string` (UUIDv4) / `UUID` | Identificador único gerado na criação |
| `customer_name` | `customerName` | `string` / `string` / `String` | `string` / `TEXT` | Nome do cliente (obrigatório) |
| `price` | `price` | `string` decimal, ex. `"150.00"` | `entity.Money` (centavos, `int64`) / `NUMERIC(12,2)` | Valor base do pedido (`> 0`) |
| `tax` | `tax` | `string` decimal, ex. `"15.00"` | `entity.Money` (centavos, `int64`) / `NUMERIC(12,2)` | Taxa/imposto aplicado (`>= 0`) |
| `final_price` | `finalPrice` | `string` decimal, ex. `"165.00"` | `entity.Money` (centavos, `int64`) / `NUMERIC(12,2)` | Valor final calculado (`price + tax`) |
| `created_at` | `createdAt` | `string` (RFC3339 UTC) | `time.Time` / `TIMESTAMPTZ` | Data/hora de criação em UTC |

Na criação (`POST /order`), `price` e `tax` aceitam número JSON (`150.00`) ou texto (`"150.00"`), com no máximo 2 casas decimais e valor máximo `9999999999.99`. Valores como `1.005` ou `1e2` são rejeitados com HTTP `400` em vez de arredondados.

### Por que dinheiro não usa `float64`

`float64` é ponto flutuante binário e não representa a maioria das frações decimais com exatidão: somar dez vezes `0.10` dá `0.9999999999999999`, e arredondar `1.005` para 2 casas dá `1.00`. Por isso:

- **Domínio:** `entity.Money` guarda centavos em `int64`. As contas (`final_price = price + tax`) são exatas.
- **Banco:** `NUMERIC(12,2)`, também exato. O repositório grava o texto decimal (`"150.00"`) e lê `(price * 100)::BIGINT`, sem passar por `float64`.
- **Entrada REST:** o corpo é lido com `json.Number`, que preserva o texto enviado, e convertido para centavos por `entity.ParseMoney`.
- **Saída:** os três protocolos recebem o mesmo texto com 2 casas, formatado em um único lugar (`Money.String()`, chamado no DTO do caso de uso). Foi escolhido texto porque o `Float` do GraphQL e o `double` do protobuf são ponto flutuante, o `Int` do GraphQL tem só 32 bits, e o `int64` do protobuf aparece entre aspas no JSON do grpcurl.

## Exemplos Executáveis

### 1. REST (`api.http` ou `curl`)

Use o arquivo `api.http` na raiz (compatível com REST Client do VS Code e HTTP Client da JetBrains) ou `curl`. As requisições 1 e 2 criam dois pedidos distintos, a 3 lista por REST e a 4 lista os mesmos pedidos por GraphQL (operação `ListOrders`), para conferir os ids retornados.

```bash
# Criar pedido 1
curl -s -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"customer_name":"Ana Souza","price":150.00,"tax":15.00}'

# Criar pedido 2
curl -s -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"customer_name":"Bruno Lima","price":299.90,"tax":20.10}'

# Listar pedidos
curl -s http://localhost:8000/order
```

### 2. gRPC (`grpcurl`, Evans ou Postman)

O servidor tem *Server Reflection* habilitado, então nenhum cliente precisa do arquivo `.proto`. O contrato está em `internal/infra/grpc/proto/order.proto`.

**[`grpcurl`](https://github.com/fullstorydev/grpcurl) via Docker**, sem instalar nada. Funciona em Linux, macOS e Windows porque usa a rede do Compose (`truecloud-orders_default`) e o nome do serviço (`app`):

```bash
docker run --rm --network truecloud-orders_default fullstorydev/grpcurl -plaintext -emit-defaults -d '{}' app:50051 pb.OrderService/ListOrders
```

**`grpcurl` instalado localmente:**

```bash
grpcurl -plaintext list localhost:50051                                   # lista os serviços
grpcurl -plaintext describe localhost:50051 pb.OrderService               # mostra o contrato
grpcurl -plaintext -emit-defaults -d '{}' localhost:50051 pb.OrderService/ListOrders
```

A flag `-emit-defaults` faz o banco vazio aparecer como `{"orders": []}`. Sem ela, o grpcurl mostra `{}`, porque no proto3 um campo `repeated` vazio não é enviado. Os dois casos significam lista vazia.

**[Evans](https://github.com/ktr0731/evans):** `echo '{}' | evans --host localhost --port 50051 -r cli call pb.OrderService.ListOrders`. Use `-r repl` no lugar de `-r cli call ...` para o modo interativo.

**Postman:** *New* → *gRPC*, URL `localhost:50051`, aba *Service definition* → *Using server reflection*, método `OrderService/ListOrders`, mensagem `{}`.

### 3. GraphQL (Playground ou `curl`)

Acesse o Playground em `http://localhost:8080/` e execute a consulta abaixo, use a requisição 4 do `api.http` ou execute a operação nomeada `ListOrders` via `curl`:

```bash
curl -s -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"operationName":"ListOrders","query":"query ListOrders { listOrders { id customerName price tax finalPrice createdAt } }"}'
```

Consulta para o Playground:

```graphql
query ListOrders {
  listOrders { id customerName price tax finalPrice createdAt }
}
```

Os exemplos `curl` usam sintaxe de shell POSIX (bash/zsh, Git Bash). No PowerShell, prefira o `api.http` ou o Playground, porque ele altera as aspas do JSON passado ao `curl.exe`.

## Testes Automatizados

Os testes do `ListOrdersUseCase` (`internal/usecase/list_orders_test.go`) rodam sem servidor e sem banco real, usando um *stub* da interface `OrderLister`. Também há testes de domínio (`internal/entity`, incluindo o tipo `Money`) e de cada adaptador (`internal/infra/web`, `internal/infra/grpc`, `internal/infra/graphql/graph`).

O teste `internal/infra/wiring/wiring_test.go` liga os três adaptadores reais a **uma única instância** de `ListOrdersUseCase`, como no `main.go`, com um repositório em memória que conta as leituras. REST e GraphQL rodam em `httptest` e o gRPC em `bufconn`, conexão em memória. Ele não precisa de servidor externo nem de banco.

O repositório também tem uma asserção de compilação (`var _ usecase.OrderLister = (*OrderRepository)(nil)`): se a implementação deixar de cumprir a interface do caso de uso, o `go build` falha.

### Executando com Go instalado

```bash
go test -v ./...                    # todos os pacotes
go test -v ./internal/usecase/      # só os testes do caso de uso
```

### Executando sem Go instalado (via Docker)

O `Dockerfile` tem um estágio `test`, usado só para testes. Ele não entra no `docker compose up`.

```bash
docker build --target test -t truecloud-orders-test .
docker run --rm --network none truecloud-orders-test go test -v ./...
docker run --rm --network none truecloud-orders-test go test -race ./...   # com o detector de corrida
```

O `--network none` deixa o contêiner sem rede nenhuma, o que mostra que os testes não dependem de servidor nem de banco.

O `-race` ativa o detector de corrida do Go. Ele importa aqui porque a aplicação roda os servidores REST, GraphQL e gRPC em goroutines ao mesmo tempo, e os testes do adaptador sobem servidores concorrentes. O detector precisa de CGO, então o estágio `test` instala `gcc` e `musl-dev` e usa `CGO_ENABLED=1`. O binário de produção continua compilado com `CGO_ENABLED=0`, estático. Para rodar `go test -race ./...` fora do Docker, é preciso ter um compilador C instalado.

### Como interpretar os resultados

- `PASS` em `TestListOrdersUseCase_EmptyList`: confirma que o banco vazio retorna slice vazio (não `nil`) e erro `nil`.
- `PASS` em `TestListOrdersUseCase_TwoDistinctOrders`: confirma a leitura íntegra de dois pedidos distintos com seus IDs e valores calculados.
- `PASS` em `TestListOrdersUseCase_ReadFailureIsNotEmptyList`: confirma que uma falha de acesso aos dados é propagada como erro (`errors.Is`) e nunca mascarada como lista vazia.
- `PASS` em `TestListOrdersUseCase_EmptyResultDiffersFromReadFailure`: contrasta no mesmo teste a consulta sem resultados (sem erro, lista vazia) e a falha de leitura (erro, sem lista).
- `PASS` em `TestCreateOrderUseCase_*` (`internal/usecase/create_order_test.go`): a criação gera UUIDs distintos, grava exatamente o pedido devolvido, rejeita entrada inválida sem chamar o repositório e propaga a falha de gravação sem confundi-la com erro de validação.
- `PASS` em `TestAllAdaptersShareTheSameListOrdersUseCase`: uma chamada em cada protocolo gera exatamente 3 leituras no mesmo repositório, e as três respostas são idênticas campo a campo.
- `PASS` em `TestAllAdaptersReturnEmptyListForEmptyRepository`: repositório vazio dá lista vazia, sem erro, nos três protocolos.
- `PASS` em `TestReadErrorReachesEveryAdapter`: a falha de leitura vira HTTP `500` no REST, erro no GraphQL e `codes.Internal` no gRPC.
- Com `-race`, a saída `WARNING: DATA RACE` indica acesso concorrente sem sincronização, e o pacote falha. Sem esse aviso, `ok` em todos os pacotes indica que não houve corrida nos caminhos exercitados pelos testes.
- `ok  <pacote>` ao final indica que todos os testes do pacote passaram. `[no test files]` aparece nos pacotes sem testes (`cmd`, `config`, código gerado) e não é falha.
- `--- FAIL: <Teste>` seguido de `FAIL <pacote>` indica falha. A linha logo acima mostra o arquivo, a linha e a mensagem com o valor esperado e o obtido. O comando termina com código de saída diferente de zero.
