# PRP: Backend da calculadora aritmética em Go

## Resumo

Construir uma API REST em Go com arquitetura hexagonal para executar operações aritméticas, validar entradas, persistir cálculos concluídos em PostgreSQL e oferecer Swagger UI. A API escutará na porta 7070 e será consumida pelo frontend do repositório sezzle-calculator-front.

Este plano pertence ao repositório da API e fica em .codex/PRPs/plans. O usuário aprovou o plano; a implementação segue na branch de feature derivada de develop.

## User story

Como consumidor da API, quero enviar operações aritméticas com operandos validados e consultar os cálculos persistidos, para obter resultados previsíveis pela interface e por chamadas HTTP.

## Contexto observado

- O repositório contém README.md, LICENSE e .gitignore, sem código ou convenções anteriores.
- O repositório estava limpo em develop; origin/develop está disponível.
- Go e npm não foram encontrados no PATH desta sessão. Node v24.22.3 foi encontrado. Será necessário configurar Go e npm antes de validar a implementação.
- O repositório do frontend terá seu plano próprio em sezzle-calculator-front/.codex/PRPs/plans/calculadora-frontend.plan.md.

## Requisitos confirmados

- API REST em Go na porta 7070.
- Operações: adição, subtração, multiplicação, divisão, exponenciação, raiz quadrada e porcentagem.
- Porcentagem calcula X% de um valor: valor × percentual / 100.
- Validar dados/casos extremos, retornar JSON, persistir histórico em PostgreSQL e oferecer Swagger UI para testar endpoints.
- Arquitetura hexagonal, golang-migrate e godotenv.
- .env é versionado com APP_PROFILE e nomes das variáveis sem valores de ambiente; .env.develop, .env.homol e .env.prod ficam locais com os valores.
- Testes unitários de todas as unidades necessárias e testes de integração de banco/migrations/API.
- Health endpoints GET /health/live e GET /health/ready com semânticas distintas.
- Somente o plano fica em .codex/PRPs/plans; documentação geral fica em docs/.
- Criar AGENTS.md nos dois repositórios, com regras próprias de cada camada.

## Decisões técnicas propostas

- Usar net/http da biblioteca padrão.
- Usar float64 sem arredondar o resultado na API. A documentação deve explicar a precisão de ponto flutuante e declarar que o produto não é destinado a cálculos financeiros.
- Persistir apenas cálculos válidos e concluídos; erros não criam entradas de histórico.
- Usar add, subtract, multiply, divide, power, sqrt e percentage como valores de operation no JSON.
- Usar Swaggo para gerar Swagger 2.0 a partir de anotações Go e servir Swagger UI em /swagger/index.html.
- Rodar migrations automaticamente no profile develop quando AUTO_MIGRATE estiver habilitado; nos outros profiles, permitir execução explícita pelo comando de migration.

## Casos de uso e critérios

| ID | Caso | Critério esperado |
|---|---|---|
| API-01 | Somar, subtrair, multiplicar ou dividir | Dois operandos válidos retornam resultado e gravam histórico. |
| API-02 | Dividir por zero | Retornar erro de domínio HTTP 422 e não gravar histórico. |
| API-03 | Exponenciar | Retornar potência real e finita; rejeitar resultado fora do domínio ou não finito. |
| API-04 | Calcular raiz | Um radicando não negativo retorna raiz; valor negativo é rejeitado. |
| API-05 | Calcular porcentagem | Dois operandos [valor, percentual] produzem valor × percentual / 100. |
| API-06 | Entrada malformada | JSON inválido, operação desconhecida, campo extra ou aridade incorreta retornam erro JSON documentado. |
| API-07 | Consultar histórico | Listar com paginação e ordenação decrescente por data/id. |
| API-08 | Consultar cálculo por id | Retornar o registro ou HTTP 404. |
| API-09 | Testar endpoints | Swagger UI permite enviar requests com exemplos documentados. |

## Requisitos funcionais

- **RF-01:** implementar add, subtract, multiply, divide, power, sqrt e percentage.
- **RF-02:** exigir dois operandos em add/subtract/multiply/divide/power/percentage e um em sqrt.
- **RF-03:** validar JSON, operação, aridade, tamanho do body e valores numéricos finitos.
- **RF-04:** rejeitar divisor zero, radicando negativo, potência inválida e resultado NaN/Inf.
- **RF-05:** responder JSON com códigos e shape de erro estáveis.
- **RF-06:** gravar operação, operandos, resultado e data/hora UTC em PostgreSQL.
- **RF-07:** expor listagem paginada e consulta de item por id.
- **RF-08:** configurar APP_PROFILE, APP_PORT, DATABASE_URL e CORS_ALLOWED_ORIGINS.
- **RF-09:** carregar .env versionado e o profile local .env.<profile> via godotenv; ignorar valores vazios do arquivo base, validar develop/homol/prod e manter variáveis do processo com precedência.
- **RF-10:** criar e reverter o schema com golang-migrate.
- **RF-11:** fornecer Swagger UI para testar os endpoints com exemplos, modelos e erros.
- **RF-12:** documentar setup, API, migrations, testes e arquitetura.

## Requisitos não funcionais

- Domínio e casos de uso não importam pacotes HTTP ou PostgreSQL.
- Usar portas explícitas para persistência e adaptadores substituíveis.
- Usar context, queries parametrizadas, limites e graceful shutdown.
- CORS aceita somente origens configuradas.
- Não retornar detalhes internos do banco em mensagens HTTP.
- Configuração inválida deve falhar no startup com mensagem útil.
- Segredos e arquivos .env.<profile> locais nunca entram no Git; somente o .env base sem valores dos profiles é versionado.

## Contrato HTTP proposto

### POST /api/v1/calculations

Request: operation e array operands. Exemplo textual: operation add, operands [2, 3]. Para percentage, [200, 15]. Para sqrt, [9].

Sucesso: HTTP 201 com id, operation, operands, result e createdAt.

- HTTP 400: JSON inválido, campos extras, operação desconhecida ou aridade incorreta.
- HTTP 422: divisão por zero, raiz negativa, potência fora do domínio real ou resultado não finito.
- HTTP 500: falha interna com código estável e mensagem segura.

### GET /api/v1/calculations

Query parameters limit e offset; limit padrão 20 e máximo 100. Retornar itens e metadados de paginação em ordem createdAt/id decrescente.

### GET /api/v1/calculations/{id}

Retornar o registro ou HTTP 404.

### GET /health/live

Liveness: responde 200 quando o processo está funcionando. Não abre conexão nem consulta o banco.

### GET /health/ready

Readiness: responde 200 quando a API consegue receber requisições e o PostgreSQL responde ao health check. Se o banco não estiver disponível, responder 503 com erro seguro.

### Swagger

Servir em /swagger/index.html com operações, modelos, exemplos e respostas documentadas.

## Arquitetura hexagonal

- **Domínio:** operação, aridade, cálculo e erros matemáticos puros.
- **Aplicação:** casos de uso Calculate, ListHistory e GetCalculation.
- **Portas:** HistoryRepository para salvar e consultar cálculos.
- **Entrada:** handlers e roteador net/http; conversão entre HTTP/JSON e tipos da aplicação.
- **Saída:** repositório PostgreSQL.
- **Bootstrap:** configuração, logging, conexão, migrations e composição das dependências.

Fluxo: handler HTTP → caso de uso → domínio → porta HistoryRepository → adaptador PostgreSQL → resposta JSON.

### Persistência proposta

Tabela calculations:
- id BIGSERIAL PRIMARY KEY;
- operation VARCHAR com constraint de operações;
- operands JSONB NOT NULL;
- result DOUBLE PRECISION NOT NULL;
- created_at TIMESTAMPTZ NOT NULL DEFAULT now().

Criar índice para created_at e id. Sem autenticação, usuários, edição ou remoção de histórico nesta versão.

## Estrutura de arquivos proposta

- cmd/api/main.go
- cmd/migrate/main.go
- internal/domain/calculation.go e calculator.go
- internal/application/calculate.go, history.go e ports.go
- internal/adapters/inbound/http/handler.go, health_handler.go e router.go
- internal/adapters/outbound/postgres/calculation_repository.go
- internal/platform/config/config.go e database/postgres.go
- migrations/000001_create_calculations.up.sql e .down.sql
- docs/swagger.yaml e/ou arquivos Swaggo gerados
- docs/architecture.md, docs/configuration.md, docs/testing.md e docs/runbook.md
- .env versionado com nomes de variáveis; .gitignore, AGENTS.md, README.md, go.mod, Makefile e compose.yaml
- arquivos *_test.go junto aos pacotes correspondentes

O README.md da raiz será um índice curto. Somente este PRP fica em .codex/PRPs/plans; os documentos explicativos e a especificação Swagger ficam em docs/.

## Profiles e arquivos de ambiente

O .env versionado declara APP_PROFILE=develop, APP_PORT=, DATABASE_URL=, CORS_ALLOWED_ORIGINS= e AUTO_MIGRATE= sem valores de ambiente. O loader usa godotenv.Read para ler o seletor e as chaves-base, carrega .env.<profile>, descarta placeholders vazios, aplica valores do profile e preserva variáveis definidas no processo como prioridade. Criar .env.develop local com APP_PORT=7070, DATABASE_URL de desenvolvimento, CORS_ALLOWED_ORIGINS=http://localhost:5173 e AUTO_MIGRATE=true. .env.homol e .env.prod também são locais. O .gitignore deve ignorar .env.* e não ignorar o .env versionado. Não criar .env.example.
## Conteúdo obrigatório do AGENTS.md

O AGENTS.md da API deve orientar arquitetura hexagonal, comandos Go, TDD, testes completos, migrations, Swagger, health checks e segurança de configuração. Deve declarar que apenas o PRP/plan fica em .codex/PRPs/plans, que demais documentos ficam em docs/, e que não existe .env.example: .env é versionado sem valores dos profiles. O AGENTS.md do frontend deve manter as regras equivalentes.

## Plano TDD

1. **Fundação:** na branch `feature/calculadora-aritmetica` derivada de `develop`, criar go.mod, estrutura, AGENTS.md, .gitignore e .env versionado com chaves sem valores.
2. **Domínio:** escrever testes tabulares primeiro para as sete operações, aridade, números negativos/zero, decimais, divisor zero, raiz negativa, potência inválida e resultados não finitos; então implementar.
3. **Aplicação:** testar com repositório fake persistência de sucesso, ausência de persistência para erro, propagação de falha e consultas paginadas; depois implementar casos de uso e portas.
4. **PostgreSQL:** escrever testes de integração contra banco descartável; criar migrations up/down e adapter; validar round trip, paginação, ordenação, item ausente e sequência up/down/up.
5. **HTTP/Swagger/health:** escrever httptest para sucesso, payload malformado, campos extras, operação/arity inválidas, erros matemáticos, histórico, 404, limites, CORS, /health/live e /health/ready; implementar handlers; gerar docs Swagger em docs/.
6. **Configuração:** testar seleção de profile, precedência do ambiente, profile desconhecido, porta/DSN/CORS inválidos; implementar godotenv e bootstrap.
7. **Integração e docs:** verificar API na porta 7070, Swagger UI, health endpoints, Postgres, histórico, README e documentação separada em docs/.

## Cobertura de testes necessária

- **Domínio:** tabela completa de operações, aridade, limites, operandos negativos/zero, precisão float64, raiz inválida, divisor zero, potência inválida e overflow.
- **Aplicação:** persistência somente no sucesso, nenhuma gravação nos erros, erros de repository, paginação, consulta por id e contexto cancelado.
- **HTTP:** métodos/rotas, status, JSON, campos extras, body limit, erro estruturado, CORS, paginação inválida, /health/live sem banco e /health/ready com sucesso/falha do banco.
- **Configuração:** .env versionado, profile local ausente/inválido, placeholders vazios, precedência do profile e do processo, porta/DSN/CORS inválidos.
- **PostgreSQL/migrations:** integração isolada para round trip, ordenação, limites, rollback, up/down/up e disponibilidade de readiness.
- **Swagger:** validar a geração, existência de todos os endpoints e respostas, além de smoke test da UI.
- **Bootstrap:** startup e shutdown, falha de DB, migration habilitada/desabilitada e encerramento gracioso.
## Comandos de validação previstos

- gofmt nos arquivos Go alterados.
- go vet ./...
- go test ./...
- go test -race ./...
- testes de integração com TEST_DATABASE_URL isolada.
- executar cmd/migrate up/down no banco descartável.
- gerar/verificar Swagger em docs/ e iniciar API em localhost:7070; validar /health/live e /health/ready.

Go não estava disponível no PATH observado; preparar o toolchain antes da implementação/validação. Nenhum teste foi executado nesta etapa de planejamento.

## Critérios de aceite

- As sete operações válidas retornam resultados corretos e persistidos.
- Entradas inválidas, erros matemáticos e overflow retornam JSON e status documentados sem persistência.
- History GET paginado e GET por id funcionam.
- Migrations up/down são reversíveis.
- godotenv carrega o profile selecionado e APP_PORT usa 7070 no develop.
- CORS é configurável, /health/live não consulta o DB, /health/ready consulta o DB e Swagger UI permite testar todos os endpoints.
- Há testes unitários de domínio/aplicação/HTTP/config e teste de integração do repository.
- README aponta para documentação em docs/ e AGENTS.md documenta setup e padrões.
- O AGENTS.md registra que somente o PRP/plan fica em .codex/PRPs/plans e os demais documentos ficam em docs/.
- Testes e análise passam quando Go e PostgreSQL de teste estiverem disponíveis.
- Commits locais seguem Conventional Commits via ECC git-workflow.

## Fora de escopo

- Frontend, protótipos visuais e componentes React.
- Autenticação, contas e histórico por usuário.
- Precisão financeira decimal garantida.
- Deploy, cloud, push ou publicação de branch.
- Editar/excluir histórico e retenção automática.

## Gate

Plano aprovado pelo usuário com as ponderações registradas. Implementar seguindo TDD e skills ECC; manter arquivos de profile locais e nunca gravar valores reais no .env versionado.
