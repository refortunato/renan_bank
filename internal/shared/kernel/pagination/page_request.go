// Package pagination define os value objects de paginação compartilhados entre
// módulos. Vive no kernel: não conhece HTTP nem query strings. A conversão de
// parâmetros de requisição (strings) para PageRequest é responsabilidade do
// entrypoint; aqui trabalhamos apenas com inteiros já parseados.
package pagination

const (
	// DefaultPage é a página inicial quando nenhuma (ou uma inválida) é informada.
	DefaultPage = 1

	// DefaultLimit é a quantidade de itens por página quando nenhuma é informada.
	DefaultLimit = 10

	// MaxLimit protege o banco contra páginas excessivamente grandes.
	MaxLimit = 100
)

// PageRequest representa os parâmetros de uma consulta paginada. É um value object:
// imutável e construído já normalizado, de modo que offset nunca fica inconsistente
// com page e limit.
type PageRequest struct {
	page   int
	limit  int
	offset int
}

// NewPageRequest normaliza os parâmetros e calcula o offset. Valores inválidos não
// geram erro: a paginação não deve falhar uma requisição — page e limit são ajustados
// para os defaults e o limit é limitado a MaxLimit.
func NewPageRequest(page, limit int) PageRequest {
	normalizedPage := normalizePage(page)
	normalizedLimit := normalizeLimit(limit)
	return PageRequest{
		page:   normalizedPage,
		limit:  normalizedLimit,
		offset: (normalizedPage - 1) * normalizedLimit,
	}
}

func normalizePage(page int) int {
	if page < DefaultPage {
		return DefaultPage
	}
	return page
}

func normalizeLimit(limit int) int {
	if limit < 1 {
		return DefaultLimit
	}
	if limit > MaxLimit {
		return MaxLimit
	}
	return limit
}

// Getters — acesso controlado aos campos privados.
func (request PageRequest) Page() int   { return request.page }
func (request PageRequest) Limit() int  { return request.limit }
func (request PageRequest) Offset() int { return request.offset }
