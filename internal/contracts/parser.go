package contracts

//go:generate mockgen -source=parser.go -destination=../../mocks/parser/parser.go -package=mockparser
type Parser[T Number] interface {
	Parse(expression string) (Expression[T], error)
}
