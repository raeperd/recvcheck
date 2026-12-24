package generics

type Box[T any] struct{ v T } // want `the methods of "Box" use pointer receiver and non-pointer receiver.`

func (b *Box[T]) Set(v T) { b.v = v }

func (b Box[T]) Get() T { return b.v }

type Pair[K comparable, V any] struct { // want `the methods of "Pair" use pointer receiver and non-pointer receiver.`
	k K
	v V
}

func (p *Pair[K, V]) Set(k K, v V) { p.k, p.v = k, v }

func (p Pair[_, V]) Value() V { return p.v }

type Paren struct{ n int } // want `the methods of "Paren" use pointer receiver and non-pointer receiver.`

func (p *(Paren)) Inc() { p.n++ }

func (p (Paren)) N() int { return p.n }

type ParenBox[T any] struct{ v T } // want `the methods of "ParenBox" use pointer receiver and non-pointer receiver.`

func (p (*ParenBox[T])) Set(v T) { p.v = v }

func (p (ParenBox[T])) Get() T { return p.v }

// Stack.Push is excluded by its bare name.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s Stack[T]) Len() int { return len(s.items) }

// UnmarshalJSON is excluded by default.
type Option[T any] struct{ v T }

func (o *Option[T]) UnmarshalJSON([]byte) error { return nil }

func (o Option[T]) Get() T { return o.v }

type Consistent[T any] struct{ v T }

func (c *Consistent[T]) Set(v T) { c.v = v }

func (c *Consistent[T]) Get() T { return c.v }
