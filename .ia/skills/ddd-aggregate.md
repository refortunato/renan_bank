# Skill: Criar Aggregate Root

Aplicável em qualquer linguagem orientada a objetos: Go, Java, Kotlin, PHP, TypeScript.

O Aggregate Root é o único ponto de entrada para um cluster de objetos de domínio.
Repositórios e use cases interagem apenas com o Root — nunca com suas entidades filhas.

## Quando usar Aggregate vs Entity simples vs Value Object

| Situação | Escolha |
|---|---|
| Objeto com identidade, sem filhos com invariantes conjuntas | Entity simples (também é um Aggregate Root) |
| Cluster de objetos com regra que deve valer para o conjunto | Aggregate com Root e entidades filhas |
| Representa uma quantidade ou medida sem identidade própria | Value Object |

## Aggregates deste projeto

```
Account (Aggregate Root)
└── Money { amount: int64, currency: string }   ← Value Object

Transfer (Aggregate Root)
├── TransactionEntry { accountID, amount, type: Debit }   ← entidade filha
└── TransactionEntry { accountID, amount, type: Credit }  ← entidade filha
```

## Estrutura de um Aggregate Root

```
// Aggregate Root: Transfer

campos privados:
    id          : UUID
    fromID      : UUID
    toID        : UUID
    amount      : integer (em centavos — ver rule money)
    currency    : string
    entries     : lista de TransactionEntry   // nunca exposta como referência mutável
    status      : Status
    createdAt   : datetime

construtor New(fromID, toID, amount, currency):
    cria o objeto com todos os campos
    chama validate() — se falhar, retorna erro, não cria o objeto
    chama buildEntries() — cria os filhos internamente
    retorna o objeto criado

construtor Restore(id, fromID, toID, amount, currency, entries, status, createdAt):
    reconstitui do banco de dados sem revalidar
    usado apenas pelos repositórios

método validate() privado:
    fromID != toID        → ErrSameAccount
    amount < 0            → ErrInvalidAmount
    currency não vazia    → ErrCurrencyRequired

método buildEntries() privado:
    retorna [ Debit(fromID, -amount), Credit(toID, +amount) ]

getters públicos:
    ID(), Amount(), Currency(), Entries(), Status(), CreatedAt()
    // Entries() retorna cópia — nunca uma referência à lista interna
```

**Notas por linguagem:**
- **Go**: campos em minúsculo (privados por convenção do pacote); getters sem prefixo `Get`
- **Java/Kotlin**: `private` nos campos; getters convencionais (`getId()`, `getAmount()`)
- **TypeScript**: `private` nos campos; getters com `get id()` ou métodos explícitos
- **PHP**: `private` nos campos; getters com `getId()`, `getAmount()`

## Estrutura de um Value Object

```
// Value Object: Money

campos privados (imutáveis — sem setters):
    amount   : integer
    currency : string

construtor New(amount, currency):
    amount >= 0   → ErrNegativeAmount
    currency != "" → ErrCurrencyRequired
    retorna objeto

método equals(other: Money) → boolean:
    retorna amount == other.amount && currency == other.currency

// Value Objects NÃO têm ID
// Dois Money com mesmos valores são indistinguíveis
```

## Interface do repositório (sempre no domínio)

```
// Repositório vive no pacote do domínio — não na infra
interface TransferRepository:
    save(transfer: Transfer) → error
    findByID(id: UUID) → Transfer | error

// Nunca:
//   findEntryByID(id) — entradas só existem dentro de Transfer
//   findAllEntries()  — quem quer entradas deve buscar o Transfer
```

A implementação concreta (PostgreSQL, MySQL, in-memory) fica na camada de infra.

## Onde cada arquivo vai

```
<módulo>/<aggregate>/
├── <aggregate>           ← Aggregate Root + entidades filhas
├── money / value_objects ← Value Objects
├── errors                ← erros de domínio sentinela
├── repository            ← interface do repositório
└── <aggregate>_test      ← testes das invariantes (sem banco)

<módulo>/<aggregate>/store/ (ou infra/repository/)
└── pg_repository         ← implementação PostgreSQL
```

## Checklist ao criar um novo Aggregate

- [ ] Campos privados, sem acesso direto externo
- [ ] Construtor `New*` valida todas as invariantes antes de criar
- [ ] `Restore*` (ou equivalente) reconstitui do banco sem revalidar
- [ ] Entidades filhas nunca são expostas como referência mutável — retorne cópia
- [ ] `Repository` definido como interface no pacote do domínio
- [ ] Implementação do repositório na camada de infra
- [ ] Testes unitários das invariantes sem banco de dados
