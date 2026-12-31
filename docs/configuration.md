# Configuração

O arquivo rastreado `.env` contém apenas `APP_PROFILE` e nomes de chaves vazios. `godotenv` lê essa base e seleciona `.env.<profile>` quando o arquivo estiver disponível. A ausência do arquivo de profile é permitida: os valores podem vir inteiramente das variáveis do processo, como no Railway. Variáveis do processo têm precedência sobre profile e base. Profiles aceitos: `develop`, `homol` e `prod`. Valores sensíveis devem ser fornecidos fora do Git.

| Variável | Obrigatória | Descrição |
|---|---|---|
| `APP_PROFILE` | sim | `develop`, `homol` ou `prod`; vem do `.env` base, podendo ser sobrescrita pelo processo |
| `APP_PORT` | não | Porta HTTP para execução local; padrão 7070 |
| `PORT` | não | Porta injetada pelo Railway; quando presente, prevalece sobre `APP_PORT` |
| `DATABASE_URL` | sim | URL PostgreSQL, por exemplo `postgres://user:password@host:5432/calculator?sslmode=disable` |
| `CORS_ALLOWED_ORIGINS` | não | Lista de origens HTTP/HTTPS separadas por vírgula |
| `AUTO_MIGRATE` | não | Se `true`, aplica migrations no startup; mantenha `false` em ambientes gerenciados |

Em desenvolvimento, edite os valores locais de `.env.develop`. Os arquivos `.env.homol` e `.env.prod` são locais e ignorados pelo Git. `.env.example` não é usado neste repositório.

## Railway

Configure as variáveis na aba **Variables** do serviço da API. Não crie ou versione `.env.homol` no deploy.

| Variável | Valor |
|---|---|
| `APP_PROFILE` | `homol` |
| `DATABASE_URL` | referência ao Postgres gerenciado, por exemplo `${{Postgres.DATABASE_URL}}` |
| `CORS_ALLOWED_ORIGINS` | origem HTTPS do frontend publicado |
| `AUTO_MIGRATE` | `false` quando as migrations são executadas como etapa separada |
| `PORT` | fornecida pelo Railway; a API escuta esse valor automaticamente |

O arquivo local `.env.homol` permanece ignorado pelo Git. As variáveis do serviço são disponibilizadas diretamente ao processo.
