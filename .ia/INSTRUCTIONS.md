# Renan Bank — Instructions

Aplicação de estudo de transferências bancárias em Go.
Objetivo principal: aprender concorrência segura, consistência de dados e domínio financeiro.

## Stack

- **Go 1.23+**
- **PostgreSQL** — transações ACID, nunca sacrificar consistência por performance
- **pgx/v5** — driver direto, sem ORM
- **SQL explícito** — queries legíveis e rastreáveis

## Arquitetura

DDD (Domain-Driven Design) com Clean Architecture:

```
internal/<aggregate>/
├── <aggregate>.go        ← Aggregate Root, Value Objects, erros de domínio
├── repository.go         ← interface do repositório (depende só do domínio)
├── usecase/              ← orquestração: busca, chama domínio, persiste
└── store/
    └── pg_repository.go  ← implementação PostgreSQL
```

Regra de dependência: domínio não conhece banco, HTTP ou qualquer infra.
Use cases conhecem o domínio e as interfaces de repositório.
Infra (store/, controllers/) conhece tudo.

## Domínio

Aggregates e seus invariantes:

- `Account` (Aggregate Root)
  - Value Object: `Money{amount int64, currency string}`
  - Invariante: saldo nunca fica negativo
- `Transfer` (Aggregate Root)
  - Entidades filhas: `TransactionEntry` (debit + credit)
  - Invariante: débito e crédito existem juntos ou não existem (partidas dobradas)
  - Invariante: contas de origem e destino são diferentes
  - Conversão de moeda explícita se currencies diferentes

## Layout do projeto

```
cmd/server/                        → entrypoint e wiring de dependências (composição root)
internal/
├── account/                       → módulo Account
│   ├── core/domain/               → Account aggregate, Money value object
│   ├── core/application/          → use cases, repository interfaces
│   ├── infra/repositories/        → implementação PostgreSQL
│   └── entrypoint/web/controllers/→ HTTP controller agnóstico ao framework
├── transfer/                      → módulo Transfer (área crítica de concorrência)
│   ├── core/domain/               → Transfer aggregate, TransactionEntry
│   ├── core/application/          → use cases, application services, interfaces
│   ├── infra/repositories/
│   └── entrypoint/web/controllers/
├── currency/                      → conversão e validação de moedas
│   ├── core/domain/
│   ├── core/application/gateways/ → interface para API de câmbio externa
│   └── infra/gateways/            → implementação do client de câmbio
└── shared/                        → código compartilhado entre módulos
    ├── kernel/                    → conceitos de domínio/aplicação (errors, pagination, identifier)
    └── platform/                  → cross-cutting técnico (web/advisor, logger, observability, server)
migrations/                        → arquivos SQL de migração
```

Consulte `rules/architecture.md` para a regra completa de estrutura e dependências.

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
