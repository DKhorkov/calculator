package contracts

//go:generate mockgen -source=command.go -destination=../../mocks/command/command.go -package=mockcommand
type Command[T Number] interface {
	Do(a, b T) T
	Undo(a, b T) T
}
