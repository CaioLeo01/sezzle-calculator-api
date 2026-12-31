# Sezzle Calculator API

API aritmética em Go com arquitetura hexagonal, histórico PostgreSQL e Swagger UI. A API roda por padrão em `http://localhost:7070`.

## Começar

1. Edite os valores locais de `.env.develop` se necessário.
2. Inicie o PostgreSQL local com `docker compose up -d db`.
3. Rode `go run ./cmd/migrate -action up` ou mantenha `AUTO_MIGRATE=true` no profile.
4. Inicie `go run ./cmd/api`.
5. Abra `http://localhost:7070/swagger/` para testar endpoints.

O `.env` rastreado declara os nomes das variáveis sem valores do profile. Arquivos `.env.*` são locais e ignorados. Não existe `.env.example`.

## Documentação

- [API e contrato HTTP](docs/api.md)
- [Arquitetura hexagonal](docs/architecture.md)
- [Configuração e profiles](docs/configuration.md)
- [Testes e validação](docs/testing.md)
- [Operação local e migrations](docs/operations.md)
- [OpenAPI](docs/openapi.json)

## Verificação

```powershell
gofmt -w ./cmd ./internal
go vet ./...
go test ./...
go test -race ./...
```

O teste de integração PostgreSQL usa `TEST_DATABASE_URL` somente quando fornecida e cria um schema isolado.
