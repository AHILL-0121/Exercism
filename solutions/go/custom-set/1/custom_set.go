package customset

import (
	"slices"
	"strconv"
	"strings"
)


type Set map[string]struct{}

func New() Set {
	return Set{}
}

func NewFromSlice(l []string) Set {
	s := New()
	for _, v := range l {
		s.Add(v)
	}
	return s
}

func (s Set) String() string {
	items := make([]string, 0, len(s))
	for v := range s {
		items = append(items, strconv.Quote(v))
	}
	slices.Sort(items)
	return "{" + strings.Join(items, ", ") + "}"
}

func (s Set) IsEmpty() bool {
	return len(s) == 0
}

func (s Set) Has(elem string) bool {
	_, ok := s[elem]
	return ok
}

func (s Set) Add(elem string) {
	s[elem] = struct{}{}
}

func Subset(s1, s2 Set) bool {
	for v := range s1 {
		if !s2.Has(v) {
			return false
		}
	}
	return true
}

func Disjoint(s1, s2 Set) bool {
	return Intersection(s1, s2).IsEmpty()
}

func Equal(s1, s2 Set) bool {
	return len(s1) == len(s2) && Subset(s1, s2)
}

func Intersection(s1, s2 Set) Set {
	result := New()
	for v := range s1 {
		if s2.Has(v) {
			result.Add(v)
		}
	}
	return result
}

func Difference(s1, s2 Set) Set {
	result := New()
	for v := range s1 {
		if !s2.Has(v) {
			result.Add(v)
		}
	}
	return result
}

func Union(s1, s2 Set) Set {
	result := New()
	for _, s := range []Set{s1, s2} {
		for v := range s {
			result.Add(v)
		}
	}
	return result
}