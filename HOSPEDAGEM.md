# KeyStock: inicialização e hospedagem

## Configuração local

Use [`estoque_de_chave/.env.example`](./estoque_de_chave/.env.example) como modelo. Se ainda não houver um arquivo local, copie-o para `estoque_de_chave/.env` e substitua todos os valores de exemplo, especialmente `POSTGRES_PASSWORD`, `JWT_SECRET` e `BOOTSTRAP_ADMIN_PASSWORD`. Não sobrescreva um `.env` existente e não o envie ao Git.

`BOOTSTRAP_ADMIN_PASSWORD` deve ter pelo menos 8 caracteres. Na primeira inicialização com a tabela `users` vazia, o backend cria `andreysantos@chipcode.com` como administrador, armazenando a senha com bcrypt. Se já houver qualquer usuário, o bootstrap não cria nem altera contas.

## Docker Compose

Execute na raiz do repositório. O volume persistente `keystock_data` é mantido:

```powershell
docker compose --env-file .\estoque_de_chave\.env -f .\estoque_de_chave\docker-compose.yml up -d --build
docker compose --env-file .\estoque_de_chave\.env -f .\estoque_de_chave\docker-compose.yml ps
```

O Compose inicia PostgreSQL, pgAdmin e backend. O backend aguarda o healthcheck do PostgreSQL e conecta usando `postgres:5432` pela rede Docker. A aplicação executa as migrations versionadas durante a inicialização e, em seguida, tenta o bootstrap do primeiro administrador. Endereços locais:

- API: `http://localhost:8080`
- Healthcheck da API: `http://localhost:8080/health`
- pgAdmin: `http://localhost:5050`
- PostgreSQL acessível pelo host: `localhost:5432`

Para executar o backend fora do Docker, inicie somente o banco e o pgAdmin:

```powershell
docker compose --env-file .\estoque_de_chave\.env -f .\estoque_de_chave\docker-compose.yml up -d postgres pgadmin
go run ./backend/cmd
```

Nesse modo, a conexão usa `DB_HOST=localhost`. As migrations e o bootstrap também são executados ao iniciar o backend.

O serviço PostgreSQL cria o banco configurado em `POSTGRES_DB`; criar o banco não cria as tabelas da aplicação. As tabelas são criadas pelo runner de migrations do backend, com controle em `schema_migrations`. Cada arquivo é executado uma vez, em ordem, dentro de uma transação. Não é necessário montar `backend/migrations` em `/docker-entrypoint-initdb.d`.

## Testar o login

Depois que a API estiver em execução, envie as credenciais de bootstrap configuradas no seu `.env`:

```powershell
$body = '{"email":"andreysantos@chipcode.com","senha":"SUBSTITUA_PELA_BOOTSTRAP_ADMIN_PASSWORD"}'
Invoke-RestMethod -Uri http://localhost:8080/login -Method Post -ContentType 'application/json' -Body $body
```

Uma senha incorreta retorna `401`. Uma falha de consulta ou conexão com o banco retorna erro de servidor, não é reportada como senha incorreta.

## Recuperação de senha

As rotas são `POST /recuperar-senha` e `POST /redefinir-senha`. A primeira responde com uma mensagem genérica para não revelar se o e-mail existe. Sem SMTP configurado, retorna `503` e não gera tokens inacessíveis.

Para habilitar o envio real, configure todas estas variáveis no `.env`:

- `SMTP_HOST`
- `SMTP_PORT` (normalmente `587`)
- `SMTP_USERNAME`
- `SMTP_PASSWORD`
- `SMTP_FROM`

O provedor deve suportar STARTTLS. O link é enviado para `FRONTEND_URL/redefinir-senha?token=...`. Os tokens são armazenados apenas como hash, expiram em uma hora e são consumidos atomicamente junto com a atualização da senha. A nova senha deve ter pelo menos 8 caracteres.

## Verificação

Os testes unitários não precisam de um banco. Para executar também o teste de integração PostgreSQL, defina `TEST_DATABASE_URL` para um banco **descartável de testes**; a suíte aplica migrations nesse banco:

```powershell
go test ./...
go vet ./...
```

## Hospedagem

- Configure `DATABASE_URL` com a URL PostgreSQL do provedor e `sslmode=require`.
- Configure `JWT_SECRET` com pelo menos 32 caracteres aleatórios.
- Configure `BOOTSTRAP_ADMIN_PASSWORD` como segredo do ambiente; ele só é obrigatório se `users` estiver vazia.
- Configure `FRONTEND_URL` com o domínio publicado do frontend.
- Configure as variáveis SMTP se a recuperação de senha estiver habilitada.
- A Render define `PORT` automaticamente.
- Build command: `go build -o app ./backend/cmd`
- Start command: `./app`

As migrations SQL existentes preservam a migração de logins antigos para `users`. Faça backup antes de iniciar uma versão com migrations em um banco já existente. Não remova o volume Docker para aplicar alterações.
