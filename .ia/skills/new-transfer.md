# Skill: Implementar uma transferência

Use ao implementar qualquer operação que movimenta saldo entre contas.

## Checklist obrigatório

- [ ] Operação dentro de uma transação DB (`BEGIN` / `COMMIT`)
- [ ] Lock das contas com `SELECT FOR UPDATE` em ordem crescente de ID
- [ ] Validação de saldo dentro da transação (nunca antes)
- [ ] Criação dos registros de `Transaction` para débito e crédito
- [ ] Teste de concorrência com N goroutines simultâneas

## Fluxo padrão

```
1. Validar input (IDs diferentes, amount > 0, mesma moeda ou conversão explícita)
2. BEGIN
3. Lock conta origem (ID menor primeiro)
4. Lock conta destino
5. Verificar saldo suficiente
6. Debitar origem
7. Creditar destino
8. Inserir registros de Transaction
9. COMMIT
```

## Sinal de que algo está errado

Se o teste de concorrência mostrar saldo inconsistente ao final,
o problema quase sempre é lock fora de ordem ou validação de saldo fora da transação.
