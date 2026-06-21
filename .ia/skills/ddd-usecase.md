# Skill: Criar Use Case e ApplicationService

Aplicável em qualquer linguagem orientada a objetos: Go, Java, Kotlin, PHP, TypeScript.
Consulte também: `rules/architecture.md` para entender onde cada arquivo vai.

## Quando criar UseCase vs ApplicationService

**UseCase** — use quando:
- A operação tem uma única intenção clara ("executar transferência", "criar conta")
- Opera principalmente em um aggregate
- É atômico: ou completa ou falha completamente

**ApplicationService** — use quando:
- Precisa coordenar múltiplos use cases em sequência
- Lida com falhas parciais (saga, compensação)
- Orquestra operações que cruzam múltiplos aggregates sem lógica de domínio nova

```
// UseCase: intenção simples e atômica
ExecuteTransferUseCase
    → usa TransferRepository e AccountRepository
    → opera no Transfer aggregate

// ApplicationService: workflow coordenado
ProcessScheduledTransfersApplicationService
    → chama ExecuteTransferUseCase (N vezes)
    → chama SendNotificationUseCase
    → lida com falhas parciais entre as chamadas
```

UseCase NUNCA chama outro UseCase. Se você sentir essa necessidade, crie um ApplicationService.

## Estrutura de um UseCase

```
// Use Case: ExecuteTransfer
// Localização: <module>/core/application/use_cases/execute_transfer

struct ExecuteTransferInput:
    fromAccountID : UUID
    toAccountID   : UUID
    amount        : integer   // em centavos
    currency      : string

struct ExecuteTransferOutput:
    transferID : string
    createdAt  : datetime

class ExecuteTransfer:
    campos privados:
        accountRepository  : AccountRepository   // interface, não implementação
        transferRepository : TransferRepository  // interface, não implementação

    construtor(accountRepository, transferRepository):
        this.accountRepository  = accountRepository
        this.transferRepository = transferRepository

    método execute(context, input: ExecuteTransferInput) → ExecuteTransferOutput | error:

        // guarda de borda — não é regra de domínio, é defesa da entrada
        if input.amount <= 0:
            return error(ErrInvalidAmount)

        // busca e valida os aggregates envolvidos
        fromAccount = accountRepository.findByID(context, input.fromAccountID)
        if error: return error(ErrAccountNotFound)

        toAccount = accountRepository.findByID(context, input.toAccountID)
        if error: return error(ErrAccountNotFound)

        // cria o aggregate — ele valida as invariantes de domínio
        transfer = Transfer.New(
            input.fromAccountID,
            input.toAccountID,
            input.amount,
            input.currency,
        )
        if error: return error

        // persiste dentro de transação de banco (ver rules/concurrency.md)
        transferRepository.save(context, transfer)
        if error: return error

        return ExecuteTransferOutput(
            transferID: transfer.ID(),
            createdAt:  transfer.CreatedAt(),
        )
```

## Estrutura de um ApplicationService

```
// ApplicationService: ProcessScheduledTransfers
// Localização: <module>/core/application/application_services/

class ProcessScheduledTransfersApplicationService:
    campos privados:
        executeTransfer    : ExecuteTransferUseCase
        sendNotification   : SendNotificationUseCase
        scheduledTransferRepository : ScheduledTransferRepository

    método process(context) → error:
        pending = scheduledTransferRepository.findAllPending(context)

        for each transfer in pending:
            output, err = executeTransfer.execute(context, ExecuteTransferInput{...})

            if error:
                // lida com falha individualmente — não aborta o lote todo
                log(err)
                continue

            sendNotification.execute(context, SendNotificationInput{
                accountID:  transfer.fromAccountID,
                transferID: output.transferID,
            })
```

## Regras

**Um use case = um arquivo.**
Não agrupe use cases em um único arquivo por aggregate.

**Input e Output são structs simples.**
Nunca exponha Aggregates ou Value Objects diretamente para fora do use case.
O caller não precisa saber que existe um `Transfer` internamente.

**Use case não conhece o protocolo de entrega.**
Não importa HTTP status codes, não faz JSON, não sabe que existe um controller.

**Erros sobem sem wrapping excessivo.**
O controller/handler é responsável por mapear erros de domínio para respostas HTTP.

## Onde cada arquivo vai

```
<module>/core/application/
├── use_cases/
│   ├── execute_transfer        ← um arquivo por use case
│   ├── execute_transfer_test   ← mock do repository, testa o fluxo
│   ├── get_transfer
│   └── list_transfers
└── application_services/
    ├── process_scheduled_transfers
    └── process_scheduled_transfers_test
```

## Teste de UseCase

Mock do repositório — testa o fluxo de orquestração, não a persistência.

```
teste: execute com saldo insuficiente

    dado:
        accountRepository retorna conta com saldo 50 centavos
        transferRepository mockado

    quando:
        executeTransfer.execute(input com amount = 100)

    então:
        retorna ErrInsufficientFunds
        transferRepository.save nunca foi chamado

teste: execute concorrente (ver rules/concurrency.md)

    dado:
        10 goroutines / threads executando a mesma transferência simultaneamente

    quando:
        todas completam

    então:
        saldo total não mudou (soma de todos os saldos igual ao inicial)
        nenhum erro de consistência retornado
```

## Notas por linguagem

- **Go**: use case como struct com método `Execute(ctx context.Context, input Input) (*Output, error)`
- **Java/Kotlin**: classe com método `execute`; retorno `Result<Output>` ou exceção de domínio
- **TypeScript**: classe com método `execute`; retorno `Promise<Either<DomainError, Output>>`
- **PHP**: classe com método `execute`; retorno tipado ou exceção de domínio
