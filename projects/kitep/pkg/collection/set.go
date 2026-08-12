package collection

import "iter"

type Set[T comparable] map[T]struct{}

func New[T comparable](elems ...T) Set[T] {
	s := make(Set[T])
	for _, e := range elems {
		s[e] = struct{}{}
	}
	return s
}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Remove(v T) {
	delete(s, v)
}

func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

func (s Set[T]) Len() int {
	return len(s)
}

func (s Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if !yield(v) {
				return
			}
		}
	}
}

func (s Set[T]) Values() []T {
	vals := make([]T, 0, len(s))
	for v := range s {
		vals = append(vals, v)
	}
	return vals
}

func Union[T comparable](a, b Set[T]) Set[T] {
	res := make(Set[T])
	for v := range a {
		res[v] = struct{}{}
	}
	for v := range b {
		res[v] = struct{}{}
	}
	return res
}
