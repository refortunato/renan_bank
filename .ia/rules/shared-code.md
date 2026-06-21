# Rule: Código Compartilhado (Shared Kernel vs Platform)

Aplicável em qualquer linguagem: Go, Java, Kotlin, PHP, TypeScript.

Código compartilhado entre módulos NÃO pode virar um depósito plano onde domínio e
framework se misturam. Ele é dividido em duas camadas com regras de dependência distintas.

## As duas categorias

```
shared/
├── kernel/        ← conceitos de domínio/aplicação compartilhados entre módulos
│   │                 NÃO conhece framework, banco, HTTP — mesma regra do domain
│   ├── errors/       ← contrato de erro da aplicação (AppError)
│   ├── pagination/   ← value objects de paginação
│   └── identifier/   ← contrato (interface) de geração de identificadores
│
└── platform/      ← cross-cutting técnico — PODE conhecer framework, infra, protocolo
    ├── web/
    │   ├── context/     ← abstração HttpRequest / HttpResponse (só em frameworks minimalistas)
    │   ├── advisor/     ← traduz AppError → resposta HTTP
    │   ├── middleware/
    │   └── server/      ← adapters de framework (Gin, Express) (só em frameworks minimalistas)
    ├── logger/
    ├── observability/
    └── identifier/      ← implementação concreta do gerador de ID
```

> **Frameworks opinativos (Spring, Quarkus, Laravel, NestJS) dispensam grande parte
> de `platform/web`.** Eles já oferecem controller, tratamento de erro e servidor
> bem abstraídos. Nesses casos, `context/` e `server/` não são necessários, e o
> `advisor/` vira a convenção nativa do framework (`@ControllerAdvice`,
> `ExceptionMapper`, `Handler`). Veja a seção "Adaptação por tipo de framework".

## Regra de dependência

```
shared/kernel    → não importa nada externo (igual à camada domain)
shared/platform  → pode importar shared/kernel; NUNCA o contrário

módulos: domain + application  → importam shared/kernel
módulos: infra + entrypoint    → importam shared/platform (e kernel se precisar)
```

Se você se pegar importando `shared/platform` dentro de um domínio ou use case,
parou: aquele conceito ou pertence ao `kernel`, ou não deveria estar ali.

## Como decidir onde um código compartilhado vai

| Pergunta | Resposta | Vai para |
|---|---|---|
| O domínio/use case precisa disso diretamente? | sim | `kernel/` |
| Isso conhece HTTP, Kafka, SQL, ou uma lib específica? | sim | `platform/` |
| É um conceito de negócio reutilizável (paginação, erro)? | sim | `kernel/` |
| É um detalhe técnico (logger, server, adapter)? | sim | `platform/` |

## Adaptação por tipo de framework

A camada `platform/` muda de tamanho conforme o framework. O princípio: não abstraia
o que o framework já abstrai bem. O `kernel/` permanece idêntico em todos os casos.

| Framework | `kernel/` | `platform/web` | Logger |
|---|---|---|---|
| Go (net/http, Gin, Echo) | completo | completo (context, advisor, server) | interface própria + impl |
| Express / Fastify | completo | completo (context, advisor, server) | interface própria + impl |
| NestJS | completo | só advisor (via exception filter) | logger nativo do Nest |
| Spring / Quarkus | completo | só advisor (via @ControllerAdvice / ExceptionMapper) | SLF4J direto |
| Laravel | completo | só advisor (via Handler) | facade Log direto |

**O que sempre existe, independente do framework:** `kernel/errors` (AppError +
categorias) e o mapeamento categoria → status. O que muda é apenas *onde* esse
mapeamento é invocado — uma função própria no advisor, ou um hook nativo do framework.

**Logging em frameworks com fachada madura:** SLF4J (Java/Kotlin) já é uma fachada
sobre Logback/Log4j2; o `Log` do Laravel idem. Nesses casos, acople o log diretamente
à fachada nativa — não crie uma interface `Logger` própria. Criar abstração sobre uma
fachada que já existe é indireção sem ganho. Em Go e TypeScript, onde não há uma fachada
padrão de mercado, mantenha uma interface `Logger` própria em `platform/logger`.

## Contrato de erro (AppError) — vive no kernel

O erro NÃO carrega status HTTP. Ele carrega uma **categoria** abstrata.
A tradução categoria → status HTTP é responsabilidade do advisor na camada `platform`.

```
// shared/kernel/errors

enum ErrorCategory:
    Validation   // entrada malformada
    Business     // viola regra de negócio
    NotFound     // recurso não existe
    Conflict     // conflito de estado (ex: saldo concorrente)
    Infra        // falha técnica (banco, rede)

struct AppError:
    code     : string         // código rastreável, ex: "TRANSFER_INSUFFICIENT_FUNDS"
    category : ErrorCategory
    message  : string         // mensagem segura para o cliente
    cause    : error | null   // erro original, NÃO exposto ao cliente

    construtor New(code, category, message):
        ...

    método Error() → string   // implementa a interface de erro da linguagem
```

```
// O núcleo reutilizável: mapear categoria → status HTTP.
// Esta função pura existe em TODOS os frameworks — só o ponto de invocação muda.

função mapCategoryToHttpStatus(category) → int:
    Validation → 400
    Business   → 422
    NotFound   → 404
    Conflict   → 409
    Infra      → 500
```

```
// Framework minimalista (Go, Express): advisor próprio em shared/platform/web/advisor

função ReturnError(response: HttpResponse, err: error):
    appError = asAppError(err)
    if appError == null:
        response.json(500, { code: "INTERNAL", message: "could not execute operation" })
        return
    status = mapCategoryToHttpStatus(appError.category)
    response.json(status, { code: appError.code, message: appError.message })
```

```
// Framework opinativo (Spring): hook nativo chama o mesmo mapeamento

@ControllerAdvice
class AppErrorHandler:
    @ExceptionHandler(AppError)
    método handle(appError) → ResponseEntity:
        status = mapCategoryToHttpStatus(appError.category)   // mesma função pura
        return ResponseEntity(status, { code: appError.code, message: appError.message })
```

## Paginação — vive no kernel

```
// shared/kernel/pagination

struct PageRequest:
    page   : int   // 1-based
    limit  : int
    offset : int   // derivado: (page - 1) * limit

    construtor New(page, limit):
        aplica defaults (page=1, limit=10) e valida limites

struct PageResult<T>:
    items      : lista de T
    page       : int
    limit      : int
    totalItems : int
    totalPages : int   // derivado: ceil(totalItems / limit)
```

`PageRequest` é construído pelo controller a partir dos query params e passado ao use case.
`PageResult` é devolvido pelo use case. Nenhum dos dois conhece HTTP.

## Identificador — contrato no kernel, implementação no platform

```
// shared/kernel/identifier — o contrato
interface IdentifierGenerator:
    generate() → string

// shared/platform/identifier — a implementação (UUID, ULID, etc.)
class UuidGenerator implements IdentifierGenerator:
    generate() → string   // delega para a lib de UUID da linguagem
```

O domínio depende da interface `IdentifierGenerator`, nunca da lib de UUID diretamente.

## Notas por linguagem

- **Go**: `shared/kernel` e `shared/platform` como pacotes; `AppError` implementa `error`;
  categoria como tipo `string` constante ou `int` com `iota`
- **Java/Kotlin**: `AppError` estende `RuntimeException`; `ErrorCategory` como `enum`;
  advisor como `@ControllerAdvice` que delega para o mapeador puro
- **TypeScript**: `AppError` estende `Error`; `ErrorCategory` como union type ou enum;
  advisor como middleware de erro
- **PHP**: `AppError` estende `\Exception`; `ErrorCategory` como enum (PHP 8.1+);
  advisor como middleware PSR-15

## O que NÃO fazer

- Nunca colocar tudo num `shared/` plano misturando domínio e framework
- Nunca fazer `shared/kernel` importar `shared/platform`
- Nunca embutir status HTTP no AppError — use categoria + mapeamento
- Nunca importar `shared/platform` dentro de domain ou application dos módulos
- Nunca criar adapter ou interface própria sobre algo que o framework já abstrai bem
  (controller do Spring/Quarkus/Laravel, fachada SLF4J) — isso é indireção sem ganho
