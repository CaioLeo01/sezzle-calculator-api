# Docker Compose

O Compose na raiz do repositório da API inicia o PostgreSQL, a API Go e o frontend React. Os dois repositórios precisam estar lado a lado com estes nomes:

```text
sezzle-calculator-api/
sezzle-calculator-front/
```

O Postgres local usa um volume nomeado para manter o histórico entre reinicializações. Esse banco é voltado ao profile `develop`; os profiles `homol` e `prod` continuam usando os bancos configurados nos ambientes correspondentes.

## Preparação

1. Tenha Docker Desktop com Docker Compose v2 instalado e em execução.
2. Não é necessário criar ou preencher `.env.develop` para usar o Compose.

O Compose fornece as configurações locais da API e do banco. O Postgres usa o banco `calculator`, o usuário `calculator` e a senha de desenvolvimento `calculator` por padrão. O host da API no Compose é `db`; o frontend no navegador usa `http://localhost:7070`.

## Iniciar a aplicação

Execute na raiz de `sezzle-calculator-api`:

```powershell
docker compose up --build -d
```

O Postgres ficará disponível em `localhost:5432`, o frontend em `http://localhost:5173` (ou `http://127.0.0.1:5173`), a API em `http://localhost:7070` e o Swagger em `http://localhost:7070/swagger/`. O Compose aguarda o Postgres ficar saudável; a API aplica as migrations automaticamente no startup. O frontend é compilado com `VITE_API_BASE_URL=http://localhost:7070`, endereço acessível pelo navegador do host. O CORS aceita as origens locais `localhost` e `127.0.0.1` nas portas 5173 (Compose) e 4173 (preview local).

Para acompanhar os serviços:

```powershell
docker compose ps
docker compose logs -f api frontend
```

Para pará-los:

```powershell
docker compose down
```

## Reconstruir após mudanças

Depois de alterar código Go ou frontend, reconstrua e reinicie os containers:

```powershell
docker compose up --build -d
```

As portas publicadas estão limitadas a `127.0.0.1` para uso local. `docker compose down` para os serviços e mantém o volume do Postgres. Se quiser personalizar o banco, defina `CALCULATOR_DB_NAME`, `CALCULATOR_DB_USER` e `CALCULATOR_DB_PASSWORD` antes de subir o Compose.
