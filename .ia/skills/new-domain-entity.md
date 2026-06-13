# Skill: Criar nova entidade de domínio

Use quando precisar adicionar uma nova entidade (ex: `Account`, `Transfer`).

## Passos

1. Crie o arquivo `internal/<entidade>/<entidade>.go` com o tipo e suas regras
2. Crie `internal/<entidade>/store.go` com a interface de repositório
3. Crie `internal/<entidade>/store_pg.go` com a implementação PostgreSQL
4. Adicione a migration SQL em `migrations/`
5. Crie `internal/<entidade>/<entidade>_test.go` com testes table-driven

## Estrutura padrão de uma entidade

```go
package account

import "github.com/renanfortunato/renan_bank/internal/currency"

type Account struct {
    ID       uuid.UUID
    Owner    string
    Balance  int64  // sempre em centavos
    Currency string // "BRL", "USD", etc.
}

type Store interface {
    Create(ctx context.Context, params CreateParams) (Account, error)
    GetByID(ctx context.Context, id uuid.UUID) (Account, error)
    GetForUpdate(ctx context.Context, id uuid.UUID) (Account, error)
    UpdateBalance(ctx context.Context, id uuid.UUID, amount int64) (Account, error)
}
```
