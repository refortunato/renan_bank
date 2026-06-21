package pagination

// PageResult carrega uma página de itens junto com os metadados de paginação.
// É genérico para servir qualquer tipo de item (entidades, DTOs de saída) sem
// duplicação. Devolvido pelos use cases; o entrypoint o serializa na resposta.
type PageResult[T any] struct {
	items      []T
	page       int
	limit      int
	totalItems int
	totalPages int
}

// NewPageResult monta o resultado paginado a partir dos itens da página atual,
// do PageRequest que originou a consulta e do total de itens existentes. O total
// de páginas é derivado — nunca informado pelo chamador, para não ficar inconsistente.
func NewPageResult[T any](items []T, request PageRequest, totalItems int) PageResult[T] {
	return PageResult[T]{
		items:      items,
		page:       request.Page(),
		limit:      request.Limit(),
		totalItems: totalItems,
		totalPages: calculateTotalPages(totalItems, request.Limit()),
	}
}

// calculateTotalPages faz a divisão arredondando para cima (ceil) sem usar float,
// evitando imprecisão: (totalItems + limit - 1) / limit.
func calculateTotalPages(totalItems, limit int) int {
	if totalItems <= 0 || limit <= 0 {
		return 0
	}
	return (totalItems + limit - 1) / limit
}

// Getters — acesso controlado aos campos privados.
func (result PageResult[T]) Items() []T      { return result.items }
func (result PageResult[T]) Page() int       { return result.page }
func (result PageResult[T]) Limit() int      { return result.limit }
func (result PageResult[T]) TotalItems() int { return result.totalItems }
func (result PageResult[T]) TotalPages() int { return result.totalPages }
