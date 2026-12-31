# Configuração

O arquivo rastreado `.env` contém apenas `APP_PROFILE` e nomes de chaves vazios. `godotenv` lê primeiro essa base, seleciona `.env.<profile>` e então considera as variáveis do processo com maior precedência. Profiles aceitos: `develop`, `homol` e `prod`. Valores sensíveis devem ser fornecidos fora do Git.

| Variável | Obrigatória | Descrição |
|---|---|---|
| `APP_PROFILE` | sim | `develop`, `homol` ou `prod`; vem do `.env` base, podendo ser sobrescrita pelo processo |
| `APP_PORT` | não | Porta HTTP; padrão 7070 |
| `DATABASE_URL` | sim | URL PostgreSQL, por exemplo `postgres://user:password@host:5432/calculator?sslmode=disable` |
| `CORS_ALLOWED_ORIGINS` | não | Lista de origens HTTP/HTTPS separadas por vírgula |
| `AUTO_MIGRATE` | não | Se `true`, aplica migrations no startup; mantenha `false` em ambientes gerenciados |

Em desenvolvimento, edite os valores locais de `.env.develop`. Os arquivos `.env.homol` e `.env.prod` são locais e ignorados pelo Git. `.env.example` não é usado neste repositório.

## Subir Postgres local

```powershell
docker compose up -d db
```

O compose local cria o banco `calculator` com usuário e senha de desenvolvimento `calculator`. Não reutilize esses valores em ambientes externos.
