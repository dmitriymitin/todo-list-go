package domain

type Optional[T any] struct {
	Value   *T
	Present bool
}
