# Rule: Valores Monetários

Dinheiro é sempre representado como `int64` em centavos. Nunca `float64`.

```go
// correto
type Amount int64  // 1050 = R$ 10,50

// errado — nunca faça isso
type Amount float64
```

- Para exibir ao usuário: divida por 100 e formate como string
- Para receber input: multiplique por 100 e converta para int64
- Moeda é sempre um campo separado do valor (`Currency string` — ex: "BRL", "USD")
- Nunca some valores de moedas diferentes sem conversão explícita
