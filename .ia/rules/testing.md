# Rule: Testes

## Estilo obrigatório: table-driven

```go
func TestExecuteTransfer(t *testing.T) {
    cases := []struct {
        name    string
        from    Account
        to      Account
        amount  Amount
        wantErr error
    }{
        {"saldo suficiente", ..., nil},
        {"saldo insuficiente", ..., ErrInsufficientFunds},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            // ...
        })
    }
}
```

## Banco de dados

- Testes de integração usam banco real via `testcontainers-go`
- Nunca mockar o banco — o objetivo do projeto é estudar o comportamento real
- Cada teste cria e destrói seu próprio container ou usa transações que fazem rollback

## Concorrência

Testes de concorrência devem usar `t.Parallel()` e executar N goroutines simultâneas
para verificar que o saldo final é consistente:

```go
// padrão para testar transferências concorrentes
const n = 10
var wg sync.WaitGroup
for i := 0; i < n; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        // executa transferência
    }()
}
wg.Wait()
// verifica que saldo total não mudou
```

## Nomenclatura

- Arquivos: `*_test.go` no mesmo pacote que o código testado
- Funções: `Test<Entidade><Comportamento>` — ex: `TestTransferExecuteInsufficientFunds`
