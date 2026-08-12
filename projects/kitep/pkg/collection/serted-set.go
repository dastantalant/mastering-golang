package collection

import (
	"cmp"
	"slices"
)

type SortedSet[T cmp.Ordered] struct {
	items []T
}

func NewSortedSet[T cmp.Ordered](initial ...T) *SortedSet[T] {
	s := &SortedSet[T]{items: make([]T, 0, len(initial))}
	for _, v := range initial {
		s.Add(v)
	}
	return s
}

func (s *SortedSet[T]) Add(v T) bool {
	idx, found := slices.BinarySearch(s.items, v)
	if found {
		return false
	}
	s.items = slices.Insert(s.items, idx, v)
	return true
}

func (s *SortedSet[T]) Remove(v T) bool {
	idx, found := slices.BinarySearch(s.items, v)
	if !found {
		return false
	}
	s.items = slices.Delete(s.items, idx, idx+1)
	return true
}

func (s *SortedSet[T]) Contains(v T) bool {
	_, found := slices.BinarySearch(s.items, v)
	return found
}

func (s *SortedSet[T]) Iterator() []T {
	return slices.Clone(s.items)
}
