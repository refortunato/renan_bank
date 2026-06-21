# Skill: Criar um novo módulo

Aplicável em qualquer linguagem: Go, Java, Kotlin, PHP, TypeScript.
Consulte `rules/architecture.md` antes de criar qualquer arquivo.

## Checklist de criação de módulo

1. [ ] Criar a estrutura de diretórios do módulo
2. [ ] Criar o Aggregate Root em `core/domain/`
3. [ ] Criar as interfaces de repositório em `core/application/repositories/`
4. [ ] Criar os use cases em `core/application/use_cases/`
5. [ ] Criar a implementação do repositório em `infra/repositories/`
6. [ ] Criar o controller em `entrypoint/web/controllers/`
7. [ ] Registrar as rotas e fazer o wiring de dependências
8. [ ] Criar os testes (unitários do domínio + integração do repositório)

## Estrutura de diretórios a criar

```
internal/<module>/
├── core/
│   ├── domain/
│   │   ├── <aggregate>         ← Aggregate Root, Value Objects, erros de domínio
│   │   ├── domain_services/    ← se necessário
│   │   └── dtos/               ← se receber dados externos ao domínio
│   └── application/
│       ├── use_cases/
│       ├── application_services/   ← somente se houver orquestração complexa
│       ├── repositories/
│       └── gateways/               ← somente se depender de serviços externos
├── infra/
│   ├── repositories/
│   └── gateways/
└── entrypoint/
    └── web/
        └── controllers/
```

## Ordem de implementação (de dentro para fora)

```
domain → application → infra → entrypoint
```

Implementar nesta ordem garante que as camadas internas não dependem das externas
e que os contratos (interfaces) são definidos antes das implementações.

## Wiring de dependências

No ponto de entrada da aplicação (`cmd/server/` ou equivalente), monte o módulo:

```
// Wiring manual — sem framework de DI
infra:
    transferRepository = PostgresTransferRepository(database)
    accountRepository  = PostgresAccountRepository(database)

application:
    executeTransfer = ExecuteTransferUseCase(accountRepository, transferRepository)
    getTransfer     = GetTransferUseCase(transferRepository)

entrypoint:
    transferController = TransferController(executeTransfer, getTransfer)

rotas:
    POST /transfers       → transferController.create
    GET  /transfers/:id   → transferController.findByID
```

## Comunicação entre módulos

Módulos não se importam diretamente. Se o módulo `transfer` precisa de dados do
módulo `account`, ele define um gateway em `application/gateways/` e o módulo
`account` (ou a camada de infra) o implementa.

```
// transfer/core/application/gateways/account_gateway.go
interface AccountGateway:
    findBalance(context, accountID) → Balance | error

// Nunca:
import "internal/account/..."  ← acoplamento direto entre módulos
```
