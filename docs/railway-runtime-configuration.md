# Correção de configuração no Railway

Issue: [#13](https://github.com/CaioLeo01/sezzle-calculator-api/issues/13)

## Erro

O processo encerrava durante a inicialização com `read profile file .env.homol: no such file or directory`. Esse profile é ignorado pelo Git e não é implantado no container. O loader o tratava como obrigatório antes de considerar as variáveis do processo.

## Correção

- O loader aceita a ausência de `.env.<profile>` e continua validando as configurações obrigatórias vindas do ambiente.
- O `PORT` injetado pelo Railway prevalece sobre `APP_PORT` e é usado no bind HTTP e no health check. Sem `PORT`, a execução local mantém `APP_PORT` e o padrão 7070.
- `.env` continua versionado como contrato de configuração; não é necessário adicionar `.env.homol` ao repositório.

Configure no Railway as variáveis `APP_PROFILE=homol`, `DATABASE_URL`, `CORS_ALLOWED_ORIGINS` e `AUTO_MIGRATE=false`. O Railway fornece `PORT`. A [documentação oficial de health checks](https://docs.railway.com/deployments/healthchecks) confirma que a aplicação deve escutar essa variável.

## Validação

- `go test ./...`: passou, incluindo casos de profile ausente, resolução por variáveis, precedência de `PORT` e valor inválido.
- `go vet ./...`: passou.
- A integração PostgreSQL foi pulada porque `TEST_DATABASE_URL` não está configurada; nenhum banco cloud foi acessado.
