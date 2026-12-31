# Prompts relevantes — Backend Sezzle Calculator

Este documento reúne os prompts que definiram o backend e sua entrega. O texto foi consolidado a partir do histórico: repetições, mensagens de status e depuração pontual foram removidas; quando houve revisão de requisito, foi mantida a decisão mais recente.

## 1. Planejamento e fluxo de desenvolvimento

> Crie o backend de uma calculadora em Go para ser consumido por uma aplicação frontend. Antes de implementar, use o agente de PRP para documentar em `.codex/PRPs/plans` os casos de uso, critérios de aceite, requisitos funcionais e não funcionais seguindo TDD. Aguarde minha aprovação do plano antes de iniciar a implementação. Depois da aprovação, use o plugin ECC e as skills adequadas para conduzir o desenvolvimento de ponta a ponta, incluindo testes.

> Use arquitetura hexagonal, com responsabilidades bem definidas e código legível, idiomático e sustentável. Crie um `AGENTS.md` próprio do backend. Mantenha o plano em `.codex/PRPs/plans` e coloque os demais documentos em `docs/`.

## 2. Operações, API e documentação

> Implemente uma API REST de calculadora com adição, subtração, multiplicação, divisão, exponenciação, raiz quadrada e cálculo de percentual como `valor × percentual / 100`. Valide as entradas e trate divisão por zero, valores inválidos e demais casos extremos. Retorne respostas em JSON.

> Persista o histórico dos cálculos em PostgreSQL e use `golang-migrate` para modelar e versionar o banco. Inclua testes unitários para todos os comportamentos necessários, não só para o caminho principal. Documente configuração, uso da API e decisões do projeto. Inclua Swagger/OpenAPI para explorar e testar os endpoints.

> Exponha `GET /health/live` para indicar que o processo está funcionando, sem consultar o banco, e `GET /health/ready` para indicar se a API está pronta, podendo verificar a conexão com o banco.

## 3. Configuração e execução

> Configure a aplicação para ouvir na porta `7070` e permitir configurar CORS para a origem do frontend. Use `godotenv` e profiles de ambiente para carregar a configuração local. Versione somente o arquivo `.env`, usando-o como modelo com os nomes das variáveis e sem valores reais ou segredos. Não crie `.env.example`. Os arquivos `.env.develop`, `.env.homol` e `.env.prod` contêm os valores de cada profile e devem permanecer locais, ignorados pelo Git.

> No deploy em cloud, eu vou configurar manualmente as variáveis diretamente no serviço (por exemplo, no Railway), para que sejam injetadas no container. A imagem não deve depender da presença de um arquivo `.env.homol` nem conter credenciais. Use o profile local com `godotenv` em desenvolvimento.

> Histórico da decisão: o pedido inicial era versionar `.env.example`; depois foi corrigido para versionar somente `.env` como modelo sem valores reais e não criar `.env.example`. Os arquivos de profile com valores não devem ser commitados, e os valores de cloud devem ser configurados diretamente no serviço/container.

> Prepare Docker Compose para subir o frontend, o backend e um PostgreSQL local de desenvolvimento juntos. Em homologação, a API deve poder receber as variáveis do Railway e conectar ao PostgreSQL hospedado na cloud, sem depender de um arquivo `.env.homol` presente na imagem.

> Configure a documentação Swagger para que o endereço de servidor apresentado e usado para executar requests corresponda ao ambiente acessado, incluindo homologação, em vez de fixar `localhost:7070`.

## 4. CI, QA e segurança

> No GitHub Actions, rode os testes unitários do backend nos pipelines da branch `homolog` e bloqueie o deploy no Railway se os testes falharem. Depois dos testes, gere e publique como artefato os relatórios de cobertura em formato utilizável para consulta. Não configure o workflow para uma branch `homol` inexistente.

> Faça QA com o plugin ECC, valide cada operação e os comportamentos da API, registre bugs encontrados como Issues no repositório correspondente, corrija-os e feche as Issues após validar as correções. Documente os resultados em Markdown.

> Faça uma auditoria de segurança com a skill `security-audit`/ECC. Para cada problema confirmado, registre uma Issue no repositório do backend, corrija, documente a correção, valide e feche a Issue.

> Para alterações versionadas, crie uma branch de trabalho a partir da branch adequada e faça commits usando a skill de commits convencionais. Mantenha Issues no repositório correspondente e não altere o GitHub Project ao atualizar Issues.
