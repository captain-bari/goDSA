package myMap

type node struct {
	next  *node
	key   any
	value any
}

type bucket struct {
	size int
	head *node
}

type Map struct {
	buckets    []bucket
	keys       int
	loadFactor int
}

func NewMap() Map {
	return Map{
		buckets:    make([]bucket, 6),
		keys:       0,
		loadFactor: 6,
	}
}

func (m *Map) Set(key any, value any) {

}
