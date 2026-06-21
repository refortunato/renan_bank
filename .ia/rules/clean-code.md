# Rule: Clean Code

Regras aplicáveis a qualquer linguagem: Go, Java, Kotlin, PHP, TypeScript.

## Princípio base

Estas regras existem para que qualquer leitor — humano ou IA — consiga entender
e modificar um trecho de código lendo o mínimo possível de contexto.
Código que exige rastrear 10 arquivos para entender uma função viola esse princípio
tanto quanto código que junta 10 responsabilidades num único arquivo de 500 linhas.

## Nomes revelam intenção — sem abreviações

Nomes de variáveis, funções, parâmetros e tipos devem ser autoexplicativos.
Abreviações economizam caracteres e desperdiçam clareza.

```
// ruim
uc.Execute(ctx, inp)
acc, err := r.FindById(id)

// bom
useCase.Execute(ctx, input)
account, err := repository.FindById(accountID)
```

Exceções aceitáveis: `i`, `j` em loops curtos; `err` em Go (convenção da linguagem); `ctx` em Go.

## Sem números mágicos

Constantes com nome, nunca literais soltos no código.

```
// ruim
if transfer.Amount > 100000 {

// bom
const MaxTransferAmountInCents = 100_000

if transfer.Amount > MaxTransferAmountInCents {
```

## Funções curtas com responsabilidade única

- Objetivo: até 20 linhas por função
- Exceção aceitável: funções de validação com lista longa de regras — cada regra
  em uma linha, sem lógica aninhada dentro delas
- Se a função precisa de um comentário para explicar o que faz, o nome está errado

## Evite código "Hadouken" (ifs aninhados)

Prefira retorno antecipado (early return / guard clause) para reduzir aninhamento.

```
// ruim — lógica enterrada em 3 níveis de indentação
function execute(input) {
    if (input != null) {
        if (input.amount > 0) {
            if (input.fromID != input.toID) {
                // lógica real aqui
            }
        }
    }
}

// bom — cada guarda elimina o caso inválido cedo
function execute(input) {
    if (input == null)              return error("input required")
    if (input.amount <= 0)          return error("amount must be positive")
    if (input.fromID == input.toID) return error("accounts must differ")

    // lógica real aqui, sem aninhamento
}
```

## Assinatura de funções clara e legível

Quando uma função tiver mais de 3 parâmetros, use quebra de linha por parâmetro.

```
// ruim — difícil de ler num relance
function createTransfer(fromAccountID, toAccountID, amount, currency, scheduledAt, description) {

// bom — um parâmetro por linha
function createTransfer(
    fromAccountID,
    toAccountID,
    amount,
    currency,
    scheduledAt,
    description,
) {
```

O tipo de retorno deve ser visível na assinatura — nunca retorne tipos genéricos
como `Object`, `any`, ou `interface{}` quando um tipo específico é possível.

## Limite de largura de linha: 200 caracteres

Nenhuma linha deve ultrapassar 200 caracteres.
Quebre chamadas encadeadas, assinaturas longas e structs/objetos grandes em múltiplas linhas.

```
// ruim
return NewTransferResponse(transfer.ID(), transfer.Amount(), transfer.Currency(), transfer.CreatedAt(), transfer.Status())

// bom
return NewTransferResponse(
    transfer.ID(),
    transfer.Amount(),
    transfer.Currency(),
    transfer.CreatedAt(),
    transfer.Status(),
)
```
