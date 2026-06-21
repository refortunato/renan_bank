# Rule: Arquitetura de Módulos

Aplicável em qualquer linguagem: Go, Java, Kotlin, PHP, TypeScript.
Baseada em Clean Architecture + DDD. Cada módulo é autossuficiente e independente.

## Estrutura de um módulo

```
<module>/
├── core/
│   ├── domain/
│   │   ├── <aggregate>        ← Aggregate Root, entidades filhas, Value Objects
│   │   ├── domain_services/   ← lógica de domínio que não pertence a um único aggregate
│   │   └── dtos/              ← Anti-corruption layer para dados externos ao domínio
│   └── application/
│       ├── use_cases/         ← uma operação = um use case
│       ├── application_services/  ← opcional: orquestra múltiplos use cases
│       ├── repositories/      ← interfaces (o domínio define o contrato)
│       └── gateways/          ← interfaces para serviços externos (email, pagamento, etc.)
├── infra/
│   ├── repositories/          ← implementações concretas (PostgreSQL, MySQL, MongoDB, Redis)
│   └── gateways/              ← implementações concretas (HTTP clients, SDKs externos)
└── entrypoint/
    ├── web/
    │   └── controllers/       ← HTTP handlers agnósticos ao framework
    ├── kafka/
    │   └── consumers/         ← consumidores de mensagens
    └── grpc/
        └── handlers/          ← handlers gRPC
```

## Regra de dependência (inviolável)

```
domain ← application ← infra
                     ← entrypoint
```

- `domain` não conhece nada externo (sem banco, sem HTTP, sem libs)
- `application` conhece `domain` e as interfaces que definiu (repositories, gateways)
- `infra` conhece `application` (para implementar as interfaces) e o banco/serviços externos
- `entrypoint` conhece `application` (chama use cases) e o protocolo de entrega (HTTP, Kafka)

`domain` nunca importa `application`. `application` nunca importa `infra` ou `entrypoint`.

## O que vai em cada camada

### domain/

| O que | Onde | Regra |
|---|---|---|
| Aggregate Root | `domain/<aggregate>` | Campos privados, construtores com validação |
| Value Object | `domain/<aggregate>` | Imutável, sem ID, igualdade por valor |
| Domain Service | `domain/domain_services/` | Lógica que envolve múltiplos aggregates |
| Anti-corruption DTO | `domain/dtos/` | Traduz dados externos para tipos do domínio |
| Erros de domínio | `domain/<aggregate>` | Sentinelas nomeados, nunca strings |

Domain DTO serve como camada anticorrupção: quando o domínio precisa de dados de
um sistema externo (ex: cotação de câmbio), o DTO define o contrato em termos
do domínio — não nos termos da API externa.

### application/

| O que | Onde | Regra |
|---|---|---|
| UseCase | `application/use_cases/` | Uma intenção = um use case; Input/Output DTOs |
| ApplicationService | `application/application_services/` | Orquestra múltiplos use cases; use com parcimônia |
| Repository interface | `application/repositories/` | Definida pela aplicação, implementada pela infra |
| Gateway interface | `application/gateways/` | Para tudo que é externo: email, SMS, APIs, filas |

### UseCase vs ApplicationService

**UseCase**: uma única intenção do usuário/sistema; opera em um aggregate;
tem Input/Output DTOs explícitos. É atômico.

**ApplicationService**: orquestra múltiplos use cases em um workflow. Use apenas quando
há coordenação de operações que não cabem em um único use case.

```
// Quando usar UseCase direto:
ExecuteTransferUseCase        ← uma transferência, um aggregate

// Quando criar ApplicationService:
ProcessScheduledTransfersApplicationService
    ├── chama → ExecuteTransferUseCase (N vezes)
    ├── chama → SendNotificationUseCase
    └── lida com falhas parciais
```

ApplicationService chama UseCases. UseCase NUNCA chama outro UseCase.
Se você sente vontade de chamar um UseCase dentro de outro, crie um ApplicationService.

### infra/

Implementações concretas das interfaces definidas em `application/`.
Esta é a única camada que sabe o nome do banco de dados, das libs externas, dos SDKs.

### entrypoint/

Adaptadores de protocolo — traduzem o protocolo externo (HTTP, Kafka, gRPC) para
chamadas de use cases. Não contêm lógica de negócio.

## Princípio: não abstraia o que já é uma boa abstração

Abstração só se justifica quando remove um acoplamento real. O objetivo de desacoplar
é testabilidade e capacidade de substituição. Quando o framework já oferece uma fronteira
estável e idiomática, criar uma abstração própria por cima é indireção redundante —
você paga o custo sem ganhar desacoplamento.

Existem duas categorias de framework:

| Categoria | Exemplos | Como tratar |
|---|---|---|
| Opinativos / full-stack | Spring, Quarkus, Laravel, NestJS | O framework É a sua camada de plataforma. Use os idiomas dele direto. |
| Minimalistas / roteadores | Go (net/http, Gin, Echo, Fiber), Express puro | Crie uma abstração fina para manter o controller portável. |

Com frameworks opinativos:
- O controller pode ser um `@RestController` (Spring), um resource JAX-RS (Quarkus),
  ou um Controller do Laravel — sem adapter intermediário
- O tratamento de erro segue a convenção do framework (`@ControllerAdvice`,
  `ExceptionMapper`, `Handler` do Laravel) chamando o mapeador de categoria → status
- Logging pode usar a fachada nativa (SLF4J em Java) acoplada diretamente — SLF4J
  já é uma abstração sobre Logback/Log4j2; não a embrulhe numa interface própria

O que NÃO muda em nenhum caso: `domain` e `application` permanecem puros e sem
dependência de framework. A flexibilização vale apenas para `entrypoint` e `platform`.

## Controllers em frameworks minimalistas (Go, Express puro)

Quando o framework é só um roteador, o controller depende de uma abstração de
request/response — não do framework diretamente.

```
// Abstração (definida no entrypoint — não no domínio)

interface HttpRequest:
    pathParam(name: string) → string
    queryParam(name: string) → string | null
    body<T>() → T | error
    context() → Context

interface HttpResponse:
    json(statusCode: int, body: any)
    error(statusCode: int, message: string)

// Controller (não importa Gin, Echo, Fiber diretamente)

class TransferController:
    campo privado: executeTransfer: ExecuteTransferUseCase

    método handle(request: HttpRequest, response: HttpResponse):
        input = request.body<ExecuteTransferInput>()
        if error: response.error(400, error.message); return

        output, err = executeTransfer.execute(request.context(), input)
        if error: response.error(mapDomainError(err)); return

        response.json(200, output)
```

O adaptador do framework (Gin adapter, Express adapter) fica numa camada separada
e implementa as interfaces `HttpRequest` e `HttpResponse`.

**Notas por linguagem:**
- **Go**: use `net/http` da stdlib diretamente ou defina uma interface `WebContext`;
  evite importar Gin/Echo/Fiber no controller
- **TypeScript (Express/Fastify)**: interfaces `IHttpRequest` / `IHttpResponse`;
  o adapter implementa para o roteador escolhido
- **TypeScript (NestJS)**: framework opinativo — use os decorators nativos, sem adapter
- **Java/Kotlin (Spring/Quarkus)**: framework opinativo — `@RestController` ou resource
  JAX-RS direto, sem adapter; o controller delega para o use case
- **PHP (Laravel)**: framework opinativo — Controller do Laravel direto;
  para microframeworks (Slim) use PSR-7/PSR-15

## Organização dentro de `internal/` (Go) ou `src/` (outras linguagens)

Cada módulo de negócio é um diretório isolado. Módulos não se importam diretamente —
comunicação entre módulos acontece via interfaces (gateways) ou eventos.

```
internal/
├── account/          ← módulo Account
│   ├── core/
│   ├── infra/
│   └── entrypoint/
├── transfer/         ← módulo Transfer
│   ├── core/
│   ├── infra/
│   └── entrypoint/
└── shared/           ← código compartilhado, dividido em duas camadas
    ├── kernel/       ← conceitos de domínio/aplicação (erros, paginação, identifier)
    └── platform/     ← cross-cutting técnico (web, logger, observability)
```

O `shared/` segue regras de dependência próprias — consulte `rules/shared-code.md`.
`shared/kernel` é importável por domain/application; `shared/platform` por infra/entrypoint.

## O que NÃO fazer

- Nunca importar `infra` dentro de `domain` ou `application`
- Nunca colocar lógica de negócio em controllers
- Nunca ter um UseCase que chama outro UseCase — use ApplicationService
- Nunca expor o Aggregate diretamente para a camada de entrypoint — use Output DTOs
- Em frameworks minimalistas (Go, Express puro), nunca deixar o controller importar
  o framework direto — use a abstração. Em frameworks opinativos (Spring, Quarkus,
  Laravel, NestJS), use os idiomas nativos sem adapter redundante
