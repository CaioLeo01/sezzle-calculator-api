# Sezzle Calculator API

API aritmética em Go com arquitetura hexagonal, histórico PostgreSQL e Swagger UI. A API roda por padrão em `http://localhost:7070`.

## Começar

Para iniciar PostgreSQL, API e frontend em containers, rode na raiz do repositório da API:

```powershell
docker compose up --build -d
```

O Compose cria o banco local com volume persistente e a API aplica migrations no startup. O frontend precisa estar no diretório irmão `sezzle-calculator-front`. Consulte [Docker Compose](docs/docker-compose.md).

Para executar a API diretamente com Go, configure `.env.develop`, rode `go run ./cmd/migrate -action up` quando houver migrations pendentes e inicie `go run ./cmd/api`.

O `.env` rastreado declara os nomes das variáveis sem valores do profile. Arquivos `.env.*` são locais e ignorados. Não existe `.env.example`.

## Documentação

- [API e contrato HTTP](docs/api.md)
- [Arquitetura hexagonal](docs/architecture.md)
- [Configuração e profiles](docs/configuration.md)
- [Testes e validação](docs/testing.md)
- [Operação local e migrations](docs/operations.md)
- [Docker Compose para API e frontend](docs/docker-compose.md)
- [OpenAPI](docs/openapi.json)

## Verificação

```powershell
gofmt -w ./cmd ./internal
go vet ./...
go test ./...
go test -race ./...
```

O teste de integração PostgreSQL usa `TEST_DATABASE_URL` somente quando fornecida e cria um schema isolado.
