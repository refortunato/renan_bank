// Package errors define o contrato de erro padrão da aplicação (AppError),
// compartilhado por todos os módulos. Vive no kernel: NÃO conhece HTTP, framework
// ou banco de dados.
//
// Decisão de design: o AppError não carrega status HTTP. Ele carrega uma categoria
// abstrata (ErrorCategory). A tradução categoria -> status HTTP e a serialização no
// formato Problem Details ocorrem na camada de entrega (shared/platform/web/advisor),
// nunca aqui.
//
// A modelagem dos campos segue a semântica das RFCs abaixo, para que a borda HTTP
// consiga produzir uma resposta padronizada. Devs podem consultá-las:
//
//   - RFC 9457 — Problem Details for HTTP APIs
//     https://www.rfc-editor.org/rfc/rfc9457
//     Define os campos "type", "title", "status", "detail", "instance" e os
//     "extension members". Obsoleta a RFC 7807 (usada na versão anterior deste
//     padrão no projeto go_app_base).
//
//   - RFC 9110 — HTTP Semantics
//     https://www.rfc-editor.org/rfc/rfc9110
//     Define a semântica dos status codes usados no mapeamento das categorias.
//
// Mapeamento dos campos do AppError para a RFC 9457 (feito no advisor):
//
//	AppError.Code     -> extension member "code" (RFC 9457, seção 3.2)
//	AppError.Title    -> "title"  (resumo curto e estável do tipo do erro)
//	AppError.Detail   -> "detail" (explicação específica da ocorrência)
//	AppError.Category -> "status" (traduzido para o código HTTP no advisor)
package errors
