# KeyStock v2 — correções da fundação (Etapa 1.5)

## Alterações realizadas nesta entrega

- Removida a dependência da camada `application` em `adapters/persistence/gormrepo`; serviços agora recebem DTOs próprios.
- Adicionado `context.Context` às portas, serviços e repositórios alterados; operações GORM usam `WithContext`.
- Corrigido o endpoint `PATCH /produtos/:id/estoque`: usa o ID da URL, valida quantidade/tipo, executa movimentação dentro de transação e devolve o produto atualizado.
- Implementadas entradas e saídas; saída maior que o saldo é recusada.
- Incluídas tags JSON explícitas no domínio `Chave`.
- Quantidade zero passou a ser válida; quantidade negativa é rejeitada.
- Corrigidas respostas de bind inválido para HTTP 400 e erros de login sem serializar `error` diretamente.
- Reescritos testes unitários que estavam inconsistentes com o comportamento atual.

## Validação não concluída

O ambiente de execução desta entrega possui Go 1.23.2, mas o projeto declara Go 1.25.0. A tentativa de executar `go test ./...` falhou antes da compilação porque o ambiente não conseguiu baixar a toolchain 1.25 do `proxy.golang.org` (falha de DNS/rede). Portanto, não afirmamos que o backend compilou ou que os testes passaram.

O frontend não foi alterado nesta etapa. A validação de build/lint depende de instalar as dependências com `npm ci` em um ambiente com acesso ao registry.

## Pendências que exigem decisão/ambiente de produção

- O cadastro público `/criar-conta` permanece temporariamente ativo para não bloquear o fluxo atual da v1. Será substituído pelo convite na etapa de autenticação/RBAC.
- O `AutoMigrate` foi removido da inicialização. Aplicar somente as migrations versionadas em `backend/migrations` após backup e inspeção do banco.
- Ainda não foram adicionados papéis, convites, envio de e-mail, histórico de movimentações, soft delete ou migrations.
- A movimentação é transacional e bloqueia a linha durante a leitura; uma constraint `CHECK (quantidade >= 0)` ainda depende de migration planejada.
- A autenticação atual continua validando assinatura JWT, mas a verificação de usuário ativo e RBAC será implementada na etapa seguinte.

## Antes de publicar

1. Executar `go test ./...` usando Go 1.25 em ambiente com dependências disponíveis.
2. Executar `npm ci`, `npm run build` e `npm run lint` no frontend.
3. Validar o JSON real de `GET /produtos` na aba Network.
4. Testar PATCH com entrada, saída válida, saída acima do saldo, quantidade zero e ID inexistente.
5. Fazer backup do Neon antes de qualquer migration futura.
