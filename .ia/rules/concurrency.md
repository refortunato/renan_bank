# Rule: Concorrência

## Transferências concorrentes

O risco central é duas goroutines transferindo de/para as mesmas contas simultaneamente.
A solução é `SELECT FOR UPDATE` com ordem de lock determinística.

```go
// Sempre faça lock das contas em ordem crescente de ID para evitar deadlock
func lockAccountsInOrder(ctx context.Context, q *Queries, idA, idB uuid.UUID) (Account, Account, error) {
    if idA > idB {
        idA, idB = idB, idA
    }
    a, err := q.GetAccountForUpdate(ctx, idA)
    // ...
    b, err := q.GetAccountForUpdate(ctx, idB)
    // ...
}
```

## Goroutines

- Toda goroutine deve receber e respeitar um `context.Context`
- Use `errgroup` para orquestrar múltiplas goroutines com cancelamento
- Nunca compartilhe estado mutável sem sincronização — prefira channels ou `sync.Mutex`
- Ao usar `sync.Mutex`, nunca chame funções externas enquanto o lock está ativo

## Padrão para operações no banco

Toda operação crítica segue o fluxo:
1. `BEGIN` — inicia transação
2. `SELECT FOR UPDATE` — adquire lock nas linhas afetadas
3. Valida regras de negócio (saldo suficiente, etc.)
4. Executa as mutations
5. `COMMIT` — ou `ROLLBACK` em caso de erro

Nunca valide saldo fora de uma transação com lock.
