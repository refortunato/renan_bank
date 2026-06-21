// Package identifier contém a implementação concreta do contrato de geração de
// identificadores definido em shared/kernel/identifier.
package identifier

import (
	"github.com/google/uuid"

	kernel "github.com/renanfortunato/renan_bank/internal/shared/kernel/identifier"
)

// UuidGenerator gera identificadores no formato UUID versão 7.
//
// A versão 7 é ordenada por tempo (time-ordered), conforme a RFC 9562:
// https://www.rfc-editor.org/rfc/rfc9562 (seção 5.7). Isso dá localidade de índice
// em árvores B-tree do PostgreSQL — IDs gerados em sequência ficam próximos no índice,
// reduzindo fragmentação de página em comparação com o UUID v4 (totalmente aleatório).
type UuidGenerator struct{}

// Garante em tempo de compilação que UuidGenerator satisfaz o contrato do kernel.
var _ kernel.Generator = (*UuidGenerator)(nil)

// NewUuidGenerator cria um gerador de UUID v7.
func NewUuidGenerator() *UuidGenerator {
	return &UuidGenerator{}
}

// Generate retorna um novo UUID v7 em formato string. Em caso de falha na fonte de
// entropia, recorre ao UUID v4 para nunca retornar uma string vazia.
func (generator *UuidGenerator) Generate() string {
	identifier, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return identifier.String()
}
