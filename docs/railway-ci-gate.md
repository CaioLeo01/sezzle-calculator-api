# Gate de testes do Railway — API

O workflow [`backend-tests.yml`](../.github/workflows/backend-tests.yml) roda em pull requests e pushes para a branch `homolog`.

Antes de um commit dessa branch chegar ao Railway, o workflow executa `go test ./...`, `go test -race ./...` e `go vet ./...`. Um resultado diferente de zero falha o workflow. Nenhum token ou variável de produção é usado. Os testes de integração PostgreSQL continuam pulados no CI porque `TEST_DATABASE_URL` não é fornecida; a API usa o banco gerenciado somente no runtime.

## Ativar o bloqueio de deploy

No serviço da API no Railway, abra **Settings → Deploy → Wait for CI** e habilite a opção. Sem esse ajuste no Railway, o workflow informa a falha no GitHub, mas o autodeploy pode continuar. Com **Wait for CI**, o Railway aguarda as check suites do commit: workflow falho cancela o deploy; workflow concluído com sucesso permite o deploy. A opção exige que a integração GitHub do Railway tenha as permissões atualizadas.

Não adicione grupos de concorrência que cancelem execuções deste workflow: o Railway usa a conclusão do workflow no commit para decidir o deploy.
