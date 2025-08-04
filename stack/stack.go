package stack

type list struct {
	start *node
	end   *node
	len   int
}

type node struct {
	value any
	n     *node
	p     *node
}

func (s *list) Push(n any) {
	s.len++
	e := &node{
		value: n,
	}
	if s.start == nil && s.end == nil {
		s.start = e
		s.end = e
		return
	}

	e.p = s.end
	s.end.n = e
	s.end = e
}

func (s *list) PopEnd() any {
	s.len--

	v := s.end
	s.end = s.end.p

	if s.end != nil {
		s.end.n = nil
	} else {
		s.start = nil
	}

	v.p = nil
	return v.value
}

func (s *list) PopStart() any {
	s.len--
	v := s.start
	s.start = s.start.n

	if s.start != nil {
		s.start.p = nil
	} else {
		s.end = nil
	}

	v.n = nil
	return v.value
}

func (s *list) Len() int {
	return s.len
}
