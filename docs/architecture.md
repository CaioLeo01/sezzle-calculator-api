# Arquitetura

## Visão geral

A API é organizada como Ports & Adapters. `internal/domain` contém a regra matemática pura; `internal/application` executa casos de uso contra portas; `internal/adapters/inbound/httpapi` transforma HTTP/JSON em chamadas de aplicação; `internal/adapters/outbound/postgres` implementa o histórico. `cmd/api` é a raiz de composição e `internal/platform` contém configuração, conexão e migrations.

```mermaid
flowchart LR
  Client[Cliente HTTP] --> HTTP[Adaptador net/http]
  HTTP --> UseCases[Casos de uso]
  UseCases --> Domain[Domínio aritmético]
  UseCases --> Port[Porta HistoryRepository]
  Postgres[Adaptador PostgreSQL] --> Port
  Postgres --> DB[(PostgreSQL)]
```

O domínio não depende de transporte nem armazenamento. Erros matemáticos são traduzidos em respostas HTTP na borda. Uma gravação de histórico ocorre somente depois que a operação foi validada e calculada com resultado finito.

## Dados

A tabela `calculations` registra operação, operandos JSONB, resultado `DOUBLE PRECISION` e instante UTC. A chave de ordenação do histórico é `created_at DESC, id DESC`. As migrations versionadas ficam em `migrations/` e possuem operações up/down.

## Precisão

O contrato usa IEEE-754 `float64`, sem arredondamento artificial da API. Por isso, valores decimais podem apresentar as limitações usuais de ponto flutuante. Esta aplicação não deve ser usada para cálculos financeiros.
