// Package identifier define o contrato de geração de identificadores únicos.
// Vive no kernel: o domínio depende desta interface, nunca de uma lib de UUID
// diretamente. A implementação concreta vive em shared/platform/identifier.
package identifier

// Generator produz identificadores únicos como string. Manter o retorno como string
// (e não um tipo específico de UUID) evita que o domínio conheça o formato concreto
// do identificador, permitindo trocar UUID por ULID, KSUID, etc. sem tocar no domínio.
type Generator interface {
	Generate() string
}
