# Operação local

```powershell
# Configure DATABASE_URL e CORS_ALLOWED_ORIGINS no arquivo local .env.develop.
go run ./cmd/migrate -action up
go run ./cmd/api
```

Se `AUTO_MIGRATE=true`, o startup aplica migrations automaticamente. A CLI aceita `-action up`, `-action down` e `-action version`; o padrão é `up`. O endpoint de liveness não consulta PostgreSQL. A readiness falha com 503 quando o ping não funciona.

O servidor usa timeout de leitura de cabeçalho/body e shutdown gracioso ao receber Ctrl+C ou SIGTERM. Logs não registram URL do banco ou credenciais.

O histórico de segurança e as versões corrigidas das dependências estão em [Auditoria de segurança](security-audit-2026-12-31.md).
