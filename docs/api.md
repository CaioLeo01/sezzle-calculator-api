# API REST

A base local é `http://localhost:7070`. A interface Swagger UI em `/swagger/` permite enviar requests; o documento OpenAPI é servido em `/swagger/openapi.json`. O servidor documentado é relativo à origem atual: em local aponta para `localhost:7070` e, no Railway, para o domínio público da API.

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

## Limite de requisições

As rotas em `/api/` usam um token bucket por endereço de origem: até 10 requisições em rajada e reposição de 0,5 requisição por segundo por endereço. Ao atingir o limite, a API retorna `429 Too Many Requests`, o JSON de erro padrão com código `rate_limited` e o cabeçalho `Retry-After`. O limite não se aplica a `/health/*` nem a `/swagger/*`.

A chave usa o endereço TCP da conexão. `X-Forwarded-For` não é confiado. O limitador mantém até 10.000 endereços por processo e remove entradas inativas após 10 minutos. Cada réplica tem estado próprio; em implantação atrás de proxy ou com múltiplas réplicas, configure o rate limit distribuído no proxy/edge para preservar a identidade do cliente e o limite global.

## Saúde

- `GET /health/live` retorna 200 se o processo responde. Não consulta o banco.
- `GET /health/ready` faz ping ao PostgreSQL e retorna 200 ou 503.

## CORS

Configure `CORS_ALLOWED_ORIGINS` como uma lista separada por vírgulas de origens completas, sem wildcard e sem caminho, por exemplo `http://localhost:5173,http://localhost:4173`.

## Cabeçalhos de segurança

A API envia `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy` restritiva e uma CSP padrão fechada. A página Swagger mantém uma CSP própria que permite somente assets e chamadas do mesmo domínio. O bundle e o CSS do Swagger UI ficam embarcados no executável; não há dependência de CDN em runtime.
