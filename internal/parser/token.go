package parser

type tokenKind uint8

const (
	tokenEOF tokenKind = iota
	tokenNumber
	tokenOperator
	tokenOpen
	tokenClose
)

// token хранит вид токена, его текст и байтовую позицию в строке без пробелов.
type token struct {
	kind   tokenKind
	text   string
	offset int
}
