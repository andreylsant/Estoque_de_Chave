# Preparação do KeyStock para hospedagem

## Variáveis de ambiente do backend

Configure estas variáveis no serviço do backend:

- `DATABASE_URL`: URL de conexão PostgreSQL fornecida pelo Neon. Use a URL com `sslmode=require`.
- `JWT_SECRET`: segredo aleatório com pelo menos 32 caracteres. Não reutilize o exemplo do `.env.example`.
- `FRONTEND_URL`: domínio publicado no Cloudflare Pages, por exemplo `https://seu-projeto.pages.dev`.
- `PORT`: a Render define esta variável automaticamente; não é necessário cadastrá-la manualmente.

Para desenvolvimento local, copie `.env.example` para `.env` e preencha os dados do PostgreSQL local.

## Comandos para a Render

Na raiz do repositório:

- Build command: `go build -o app ./backend/cmd`
- Start command: `./app`

O projeto declara Go 1.25.0 no `go.mod`.

## Frontend no Cloudflare Pages

- Root directory: `frontend-estoque-chaves`
- Build command: `npm run build`
- Build output directory: `dist`
- Variável de ambiente: `VITE_API_URL` com a URL pública do backend Render, sem acrescentar caminhos de endpoint.

## Observações antes da publicação

- O cadastro e o login continuam públicos; as rotas `/produtos` exigem `Authorization: Bearer <token>`.
- A tabela de usuários e a tabela de chaves são criadas/atualizadas por `AutoMigrate` ao iniciar o backend.
- Os modelos de domínio deixaram de embutir `gorm.Model`, pois também declaravam um campo `Id` como chave primária. Para uma base Neon nova, as tabelas serão criadas com a chave `Id` definida pelo domínio. Se for reutilizar um banco já existente, faça backup e planeje a migração da chave primária antes de iniciar esta versão.
- O domínio de email ainda está restrito a `@chipcode.com`, conforme a regra que já existia no projeto. Essa regra deve ser confirmada antes da publicação para usuários externos.
- A movimentação de estoque e a rota usada pelo frontend ainda precisam ser corrigidas e testadas antes de considerar o sistema pronto para uso público.
