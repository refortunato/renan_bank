# Renan Bank — Instructions

Aplicação de estudo de transferências bancárias em Go.
Objetivo principal: aprender concorrência segura, consistência de dados e domínio financeiro.

## Stack

- **Go 1.23+**
- **PostgreSQL** — transações ACID, nunca sacrificar consistência por performance
- **pgx/v5** — driver direto, sem ORM
- **SQL explícito** — queries legíveis e rastreáveis

## Domínio

Entidades principais:

- `Account` — conta bancária com titular, saldo (em centavos) e moeda
- `Transfer` — transferência entre duas contas (origem e destino)
- `Transaction` — registro imutável de cada movimentação

Regras de negócio invariáveis:
- Saldo nunca pode ficar negativo após uma transferência
- Transferências entre moedas diferentes exigem conversão explícita
- Todo débito gera um crédito correspondente (partidas dobradas)
- Transferências são atômicas: ou completam totalmente ou não acontecem

## Layout do projeto

```
cmd/server/          → entrypoint da aplicação
internal/account/    → domínio de contas
internal/transfer/   → lógica de transferência (área crítica de concorrência)
internal/transaction/→ registro de movimentações
internal/currency/   → conversão e validação de moedas
migrations/          → arquivos SQL de migração
```

## O que NÃO fazer

- Nunca usar `float64` para valores monetários
- Nunca fazer transferência fora de uma transação de banco de dados
- Nunca ignorar o valor de retorno de erros
- Nunca usar `context.Background()` em handlers — sempre propagar o contexto da requisição
- Nunca fazer lock de múltiplas contas sem garantir ordem consistente (causa deadlock)

## Para outros harnesses

Se você usa Codex: crie `AGENTS.md` na raiz referenciando este diretório.
Se você usa GitHub Copilot: crie `.github/copilot-instructions.md` referenciando este diretório.
O conteúdo de referência está em `.ia/` — esta é a fonte única de verdade.
