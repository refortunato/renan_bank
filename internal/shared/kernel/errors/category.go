package errors

// ErrorCategory classifica a natureza de um AppError de forma abstrata, sem acoplar
// o domínio a protocolos de entrega. A camada de entrega (advisor) traduz cada
// categoria para o status HTTP apropriado — ver shared/platform/web/advisor.
type ErrorCategory string

const (
	// CategoryValidation indica entrada malformada ou que falha em validação sintática.
	CategoryValidation ErrorCategory = "validation"

	// CategoryBusiness indica violação de uma regra de negócio (invariante de domínio).
	CategoryBusiness ErrorCategory = "business"

	// CategoryNotFound indica que um recurso solicitado não existe.
	CategoryNotFound ErrorCategory = "not_found"

	// CategoryConflict indica conflito de estado, como concorrência sobre o mesmo recurso.
	CategoryConflict ErrorCategory = "conflict"

	// CategoryInfra indica falha técnica: banco de dados, rede, dependência externa.
	CategoryInfra ErrorCategory = "infra"
)
