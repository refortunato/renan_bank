# Rule: Tratamento de Erros

## Padrão de wrapping

```go
// sempre envolva com contexto da operação
return fmt.Errorf("transfer.Execute: %w", err)
```

## Tipos de erro do domínio

Defina erros sentinela para condições de negócio:

```go
var (
    ErrInsufficientFunds  = errors.New("insufficient funds")
    ErrAccountNotFound    = errors.New("account not found")
    ErrSameCurrencyRequired = errors.New("accounts must have the same currency")
)
```

Use `errors.Is` para verificar — nunca compare strings.

## O que não fazer

- Nunca use `panic` fora de `main` ou inicialização
- Nunca ignore erros com `_` em código de produção
- Nunca retorne `nil, nil` — se não há erro, retorne o valor; se há erro, retorne o erro
- Nunca logue e retorne o mesmo erro — escolha um: logue ou retorne (quem chama decide)
