package errors

import (
	stderrors "errors"
	"fmt"
)

// AppError é o contrato de erro padrão da aplicação. Implementa a interface error
// e suporta errors.Is / errors.As através de Unwrap.
//
// Os campos seguem a semântica da RFC 9457 (ver doc.go):
//   - Title:  resumo curto e estável do tipo do erro (não varia por ocorrência)
//   - Detail: explicação específica desta ocorrência, segura para o cliente
//   - Code:   extension member rastreável, ex: "TRANSFER_INSUFFICIENT_FUNDS"
//
// A causa subjacente (cause) é preservada para logs e inspeção interna, mas NUNCA
// é exposta na mensagem ao cliente.
type AppError struct {
	code     string
	category ErrorCategory
	title    string
	detail   string
	cause    error
}

// New cria um AppError sem causa subjacente.
func New(code string, category ErrorCategory, title, detail string) *AppError {
	return &AppError{
		code:     code,
		category: category,
		title:    title,
		detail:   detail,
	}
}

// Error implementa a interface error. A causa subjacente não é exposta aqui para
// evitar vazamento de detalhes internos — use Unwrap para inspeção.
func (appError *AppError) Error() string {
	return fmt.Sprintf("%s: %s (%s)", appError.code, appError.detail, appError.category)
}

// Unwrap expõe a causa subjacente para errors.Is e errors.As.
func (appError *AppError) Unwrap() error {
	return appError.cause
}

// WithCause retorna uma cópia do AppError anexando a causa subjacente. O AppError
// original permanece imutável, permitindo reutilizar sentinelas com causas distintas.
func (appError *AppError) WithCause(cause error) *AppError {
	copied := *appError
	copied.cause = cause
	return &copied
}

// Getters — acesso controlado aos campos privados.
func (appError *AppError) Code() string            { return appError.code }
func (appError *AppError) Category() ErrorCategory { return appError.category }
func (appError *AppError) Title() string           { return appError.title }
func (appError *AppError) Detail() string          { return appError.detail }

// AsAppError tenta extrair um *AppError de err, percorrendo a cadeia de Unwrap.
// Retorna (nil, false) se err não for nem encapsular um *AppError. Usado pelo
// advisor para decidir o status HTTP a partir da categoria.
func AsAppError(err error) (*AppError, bool) {
	var appError *AppError
	if stderrors.As(err, &appError) {
		return appError, true
	}
	return nil, false
}

// Construtores por categoria — atalhos que garantem o uso da categoria correta
// e tornam o call site mais legível no domínio.

func NewValidation(code, title, detail string) *AppError {
	return New(code, CategoryValidation, title, detail)
}

func NewBusiness(code, title, detail string) *AppError {
	return New(code, CategoryBusiness, title, detail)
}

func NewNotFound(code, title, detail string) *AppError {
	return New(code, CategoryNotFound, title, detail)
}

func NewConflict(code, title, detail string) *AppError {
	return New(code, CategoryConflict, title, detail)
}

func NewInfra(code, title, detail string) *AppError {
	return New(code, CategoryInfra, title, detail)
}
