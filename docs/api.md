# API REST

A base local é `http://localhost:7070`. A interface Swagger UI em `/swagger/` permite enviar requests; o documento OpenAPI é servido em `/swagger/openapi.json`.

## Calcular

`POST /api/v1/calculations`

```json
{"operation":"add","operands":[2,3]}
```

Operações: `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage`. A raiz recebe um operando. As demais recebem dois. Para porcentagem, envie `[valor, percentual]`: `[200,15]` resulta em `30`.

Sucesso retorna `201 Created`, o cálculo persistido e `Location: /api/v1/calculations/{id}`.

```json
{"id":1,"operation":"add","operands":[2,3],"result":5,"createdAt":"2026-12-31T00:00:00Z"}
```

Erros são JSON estável no formato `{ "error": { "code": "...", "message": "..." } }`. JSON/campos/operação/aridade inválidos retornam 400; raiz negativa, divisão por zero, potência real inválida ou resultado não finito retornam 422. Falha de armazenamento retorna 500 sem detalhes internos.

## Histórico

- `GET /api/v1/calculations?limit=20&offset=0` retorna `{ "items": [...], "pagination": { "limit": 20, "offset": 0, "total": 1 } }`.
- `limit` varia de 1 a 100; seu valor padrão é 20. `offset` padrão é 0.
- `GET /api/v1/calculations/{id}` retorna o objeto de cálculo ou 404.
- O histórico é ordenado por data e ID em ordem decrescente.

## Saúde

- `GET /health/live` retorna 200 se o processo responde. Não consulta o banco.
- `GET /health/ready` faz ping ao PostgreSQL e retorna 200 ou 503.

## CORS

Configure `CORS_ALLOWED_ORIGINS` como uma lista separada por vírgulas de origens completas, sem wildcard e sem caminho, por exemplo `http://localhost:5173,http://localhost:4173`.
