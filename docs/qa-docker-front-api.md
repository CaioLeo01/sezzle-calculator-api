# QA do front e da API no Docker

**Data:** 31/12/2026
**Ambiente:** Compose local, frontend em `5173`, API em `7070` e PostgreSQL em `5432`.

## Defeito reproduzido

O frontend foi aberto em `http://127.0.0.1:5173`. O JavaScript chamava `http://localhost:7070`, mas o Compose liberava no CORS apenas `http://localhost:5173`. O Chrome registrou a falha no preflight `OPTIONS` e bloqueou o `POST /api/v1/calculations` antes de a calculadora receber a resposta.

## Correção aplicada

- O Compose e o profile local da API autorizam `localhost` e `127.0.0.1` nas portas `5173` e `4173`.
- `TestCORSAndSwagger` valida preflight para as quatro origens locais e mantém uma origem externa bloqueada.
- `docs/docker-compose.md` descreve os endereços aceitos.

## Verificação funcional pelo navegador

O teste foi executado nas duas origens usadas pelo frontend. Cálculos válidos retornaram HTTP `201`; os preflights retornaram `204`, com `Access-Control-Allow-Origin` correspondente à página. Não houve erro de conexão ou de CORS no console após a correção.

| Operação | Entrada | Resultado | ID persistido |
| --- | --- | ---: | ---: |
| Adição | 8 + 2 | 10 | 45 |
| Subtração | 9 − 4 | 5 | 46 |
| Multiplicação | 5 × 7 | 35 | 47 |
| Divisão | 8 ÷ 2 | 4 | 48 |
| Exponenciação | 2³ | 8 | 49 |
| Raiz quadrada | √9 | 3 | 50 |
| Porcentagem | 15% de 200 | 30 | 51 |
| Adição via `localhost` | 1 + 1 | 2 | 52 |
| Adição via `localhost` | 2 + 3 | 5 | 53 |

A divisão por zero enviou `{"operation":"divide","operands":[1,0]}` e recebeu HTTP `422` com erro `calculation_error`. O frontend exibiu o toast de erro e o cálculo inválido não foi gravado. O toast de sucesso também foi visto após uma resposta `201`.

O histórico listou os registros persistidos e a tela de detalhe carregou o cálculo `#51` por ID. A base de teste já continha 44 registros; os nove cálculos válidos acima foram adicionados durante a QA. Eles permanecem no volume local do Postgres.

## Swagger e health checks

- O Swagger local abriu em `http://localhost:7070/swagger/` e exibiu `/` no seletor de servidor; assim, as chamadas usam a origem atual.
- `GET /health/live` retornou `200` com `{"status":"ok"}`.
- `GET /health/ready` retornou `200` com `{"status":"ready"}`.
- A inspeção da rede do frontend não mostrou chamadas a nenhum endpoint de health.

## Testes automatizados

- API: `go test ./...` passou em todos os pacotes.
- API: `go vet ./...` passou.
- API: `go test -race ./...` passou.
- Frontend: `tsc --noEmit` passou.
- Frontend: Vitest passou com 8 arquivos e 44 testes.
- Frontend: ESLint e a verificação de CSS inline passaram.
- Frontend: `vite build` terminou sem erro.
- Frontend: Playwright passou nos 7 cenários, incluindo cálculo/histórico, navegação responsiva, acessibilidade e altura mobile/desktop. O teste usou o Chrome instalado e a porta temporária `4173`, pois o Compose já ocupava `5173`.

## Issues

- Issue #15: servidor OpenAPI relativo verificado no Swagger local e por teste automatizado.
- Issue #16: diferença entre `localhost` e `127.0.0.1` corrigida e validada com teste de navegador e unitário.
