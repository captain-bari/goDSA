package stack

import (
	"testing"
)

func TestPushAndLen(t *testing.T) {
	l := &list{}

	if l.Len() != 0 {
		t.Errorf("expected length 0, got %d", l.Len())
	}

	l.Push(10)
	l.Push(20)
	l.Push(30)

	if l.Len() != 3 {
		t.Errorf("expected length 3, got %d", l.Len())
	}
}

func TestPopEnd(t *testing.T) {
	l := &list{}
	l.Push("a")
	l.Push("b")
	l.Push("c")

	val := l.PopEnd()
	if val != "c" {
		t.Errorf("expected 'c', got %v", val)
	}

	val = l.PopEnd()
	if val != "b" {
		t.Errorf("expected 'b', got %v", val)
	}

	val = l.PopEnd()
	if val != "a" {
		t.Errorf("expected 'a', got %v", val)
	}

	l.Push("a")
	l.Push("b")
	l.Push("c")

	val = l.PopEnd()
	if val != "c" {
		t.Errorf("expected 'c', got %v", val)
	}

	val = l.PopEnd()
	if val != "b" {
		t.Errorf("expected 'b', got %v", val)
	}

	val = l.PopEnd()
	if val != "a" {
		t.Errorf("expected 'a', got %v", val)
	}
}

func TestPopStart(t *testing.T) {
	l := &list{}
	l.Push("x")
	l.Push("y")
	l.Push("z")

	val := l.PopStart()
	if val != "x" {
		t.Errorf("expected 'x', got %v", val)
	}

	val = l.PopStart()
	if val != "y" {
		t.Errorf("expected 'y', got %v", val)
	}

	val = l.PopStart()
	if val != "z" {
		t.Errorf("expected 'z', got %v", val)
	}

	l.Push("x")
	l.Push("y")
	l.Push("z")

	val = l.PopStart()
	if val != "x" {
		t.Errorf("expected 'x', got %v", val)
	}

	val = l.PopStart()
	if val != "y" {
		t.Errorf("expected 'y', got %v", val)
	}

	val = l.PopStart()
	if val != "z" {
		t.Errorf("expected 'z', got %v", val)
	}
}

func TestPushPopMixed(t *testing.T) {
	l := &list{}

	l.Push(1)
	l.Push(2)

	if l.PopStart() != 1 {
		t.Errorf("expected 1")
	}

	l.Push(3)

	if l.PopEnd() != 3 {
		t.Errorf("expected 3")
	}

	if l.PopEnd() != 2 {
		t.Errorf("expected 2")
	}
}
