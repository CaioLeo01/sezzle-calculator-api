# Auditoria de segurança — API

Data: 31/12/2026  
Branch: `security/audit-hardening`

## Escopo e método

O ECC `security-review` foi aplicado às rotas HTTP, validação e limites de entrada, CORS, persistência SQL, configuração, Swagger UI e dependências. Foram executados `govulncheck ./...`, `go test ./...`, `go vet ./...` e uma busca local por padrões de credenciais de alta confiança. O scanner AgentShield do `security-scan` cobre configurações `.claude`; este repositório usa `.codex` e não possui configuração `.claude` para esse scanner.

A varredura de segredos encontrou zero correspondências de alta confiança no worktree. O `.env` versionado contém apenas nomes de configuração e o seletor de profile. O conteúdo de `.env.develop`, `.env.homol` e `.env.prod` não foi exibido nem incluído na análise; os três arquivos continuam ignorados pelo Git. O histórico Git não foi varrido.

## Achados registrados e corrigidos

| Issue | Achado | Correção |
| --- | --- | --- |
| [#9 — Swagger UI](https://github.com/CaioLeo01/sezzle-calculator-api/issues/9) | CSS e JavaScript eram carregados de `unpkg.com` por uma referência `@5` flutuante. | Swagger UI 5.36.0 agora é embarcado e servido pelo backend. A inicialização está em arquivo JavaScript local, sem script inline. A licença e avisos do pacote estão em `docs/licenses/`. |
| [#10 — limite de requisições](https://github.com/CaioLeo01/sezzle-calculator-api/issues/10) | As rotas de cálculo não tinham rate limit. | Token bucket por endereço TCP: burst 10, reposição 0,5 req/s, máximo de 10.000 entradas e remoção após 10 minutos de inatividade. Respostas limitadas usam HTTP 429, `Retry-After` e o envelope JSON padrão. Health e Swagger ficam fora do limite. `X-Forwarded-For` é ignorado. |
| [#11 — módulos Go vulneráveis](https://github.com/CaioLeo01/sezzle-calculator-api/issues/11) | `pgx v5.7.2` e `golang.org/x/text v0.21.0` tinham três vulnerabilidades alcançáveis. | Atualizados para `pgx v5.9.2` e `golang.org/x/text v0.41.0`, versões corrigidas apontadas pelo `govulncheck`. |

Também foram adicionados cabeçalhos `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy` e CSP. A página Swagger usa CSP que permite assets e requests apenas da própria origem.

## Verificações

- `govulncheck ./...`: **sem vulnerabilidades** após a atualização.
- `go test ./...`: passou.
- `go vet ./...`: passou.
- `go mod verify`: todos os módulos verificados.
- Testes novos cobrem headers, assets locais, resposta 429, independência de buckets, limpeza de entradas e concorrência do limitador.
- A integração PostgreSQL foi pulada porque `TEST_DATABASE_URL` não está configurada; nenhum banco cloud ou dado externo foi acessado.
- Os arquivos embarcados vieram do pacote npm [`swagger-ui-dist`](https://www.npmjs.com/package/swagger-ui-dist) 5.36.0. SHA-256 do bundle: `B164C5A22535E40DAE08C00271674A67E437EC195098C55FCEDF8FFAC7AC3C88`. SHA-256 do CSS: `7EB9F5A125E4BC9B3F0B71869B66D1A3D7C501F972F53D44EF91C2AE6C5BDA5E`.

`go test -race ./...` não pôde ser executado neste ambiente: a instalação local é `windows/386`, configuração para a qual o detector informa `-race is not supported on windows/386`. A tentativa com `GOARCH=amd64` e cgo falhou porque o GCC instalado é de 32 bits (`cc1.exe: 64-bit mode not compiled in`). O teste funcional concorrente do limitador passou no `go test ./...`.

## Limites da mitigação

O rate limit é local a cada processo. Em ambiente com proxy ou réplicas, use um limite distribuído na borda, pois o backend não confia em cabeçalhos de forwarding sem uma configuração explícita de proxy confiável. TLS deve ser terminado no ingress ou proxy de produção.
