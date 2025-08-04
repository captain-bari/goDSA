package main

import (
	"container/heap"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrAssumeRole error = errors.New("failed to assume role in AWS")

func e() error {
	return ErrAssumeRole
}

func e2() error {
	return fmt.Errorf("wrapping %v", ErrAssumeRole)
}

func main() {

	e1 := e()
	e1 = e2()

	if errors.Is(e1, ErrAssumeRole) {
		fmt.Println("ErrAssumeRole")
	}

	fmt.Println(
		strings.ToLower(string('2')) == strings.ToLower(string('b')),
	)
	a := [10]element{}

	slices.SortStableFunc(a[:], func(a, b element) int {
		if a.freqency < b.freqency {
			return -1
		} else if a.freqency > b.freqency {
			return 1
		}
		return 0
	})
	fmt.Println(topKelementHeap([]int{1, 1, 1, 2, 2, 3}, 2))
}

type maxHeap struct {
	arr []*element
}

func (h *maxHeap) Push(n any) {
	h.arr = append(h.arr, n.(*element))
}

func (h *maxHeap) Pop() any {
	last := h.arr[len(h.arr)-1]
	h.arr = h.arr[:len(h.arr)-1]
	return last
}

func (h *maxHeap) Len() int {
	return len(h.arr)
}

func (h *maxHeap) Swap(i, j int) {
	h.arr[i], h.arr[j] = h.arr[j], h.arr[i]
}

func (h *maxHeap) Less(i, j int) bool {
	return h.arr[i].freqency > h.arr[j].freqency
}

type element struct {
	value    int
	freqency int
}

func topKelementHeap(nums []int, k int) []int {
	res := make([]int, k)

	m := make(map[int]int)
	for _, n := range nums {
		m[n] += 1
	}

	maxHeap := &maxHeap{
		arr: make([]*element, 0, k),
	}
	heap.Init(maxHeap)

	for num, freq := range m {
		heap.Push(maxHeap, &element{value: num, freqency: freq})
	}

	for i := 0; i < k; i++ {
		res[i] = heap.Pop(maxHeap).(*element).value
	}

	return res
}
