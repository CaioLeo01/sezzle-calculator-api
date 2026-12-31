# API Go — regras do repositório

## Escopo e documentação

- Este repositório contém somente o backend Go da calculadora.
- O PRP/plano fica em `.codex/PRPs/plans/`. Toda documentação explicativa, operação e especificação de API fica em `docs/`; não adicionar outros documentos em `.codex/`.
- `.env` é versionado somente como contrato de nomes de variáveis sem valores de profile. Os valores ficam em `.env.develop`, `.env.homol` e `.env.prod` locais. Não criar `.env.example` nem adicionar arquivos de profile ao Git.
- A porta padrão de desenvolvimento é 7070 e CORS deve usar origens explícitas.

## Arquitetura

- Preserve a arquitetura hexagonal: domínio não importa HTTP, SQL ou detalhes de infraestrutura.
- Casos de uso dependem de portas definidas na aplicação. Adaptadores HTTP e PostgreSQL implementam as portas na borda.
- Faça o wiring das dependências no bootstrap, mantenha contexto e erros com causas preservadas e não exponha detalhes internos nas respostas HTTP.
- Use queries parametrizadas e limites de página/body.

## Desenvolvimento e TDD

- Escreva primeiro testes tabulares cobrindo caminhos de sucesso, validação, falhas e limites para cada unidade necessária.
- Domínio: sete operações, aridade, números negativos/zero, precisão, divisor zero, raiz negativa, potência fora do domínio e resultados não finitos.
- Aplicação: persistência apenas em sucesso, falha de repository, paginação, busca por id e cancelamento de contexto.
- HTTP: métodos, body inválido/grande, campos extras, códigos e erros JSON, CORS, paginação, histórico, liveness sem DB e readiness com DB.
- Configuração: seleção/ausência de profile, precedência de variáveis, valores vazios, URL do banco, porta e CORS.
- PostgreSQL/migrations: integração contra banco descartável via `TEST_DATABASE_URL`, incluindo up/down/up. Nunca use um banco com dados que devam ser preservados.
- Execute `gofmt`, `go vet ./...`, `go test ./...` e `go test -race ./...` antes de concluir.

## Operação

- Use `golang-migrate` para o schema em `migrations/`; preserve pares up/down reversíveis.
- Swagger UI fica em `/swagger/`; `/health/live` não consulta o banco e `/health/ready` faz ping ao PostgreSQL.
- Profiles são carregados por `godotenv`: `.env` define o profile e chaves, `.env.<profile>` contém valores; variáveis do processo têm precedência.
