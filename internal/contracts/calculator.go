package contracts

//go:generate mockgen -source=calculator.go -destination=../../mocks/calculator/calculator.go -package=mockcalculator
type Calculator[T Number] interface {
	Execute(expression string) (T, error)
}
