# Testes e validação

Execute na raiz do repositório:

```powershell
gofmt -w ./cmd ./internal
go vet ./...
go test ./...
go test -race ./...
go test -cover ./...
```

Os testes unitários não precisam de serviços externos. O teste de integração de repositório e migration é pulado se `TEST_DATABASE_URL` estiver ausente. Quando configurado, deve apontar para um banco PostgreSQL descartável: o teste cria e remove um schema isolado dentro dele.

```powershell
$env:TEST_DATABASE_URL = "postgres://calculator:calculator@localhost:5432/calculator?sslmode=disable"
go test ./internal/adapters/outbound/postgres -run TestRepositoryAndMigrationLifecycle -v
```

Para validar o contrato manualmente, suba Postgres, configure `.env.develop`, inicie a API e abra `http://localhost:7070/swagger/`. Verifique cálculo, histórico, liveness e readiness.
