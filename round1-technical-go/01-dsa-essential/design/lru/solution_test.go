package lru

import "testing"

func TestLRU(t *testing.T) {
	c := New(2)
	c.Put(1, 1)
	c.Put(2, 2)
	if got := c.Get(1); got != 1 {
		t.Fatalf("Get(1) = %d, want 1", got)
	}
	c.Put(3, 3) // evict 2
	if got := c.Get(2); got != -1 {
		t.Fatalf("Get(2) = %d, want -1", got)
	}
	c.Put(4, 4) // evict 1
	if got := c.Get(1); got != -1 {
		t.Fatalf("Get(1) = %d, want -1", got)
	}
	if got := c.Get(3); got != 3 {
		t.Fatalf("Get(3) = %d, want 3", got)
	}
	if got := c.Get(4); got != 4 {
		t.Fatalf("Get(4) = %d, want 4", got)
	}
}

func TestLRUUpdate(t *testing.T) {
	c := New(2)
	c.Put(1, 1)
	c.Put(1, 10)
	if got := c.Get(1); got != 10 {
		t.Fatalf("update Get(1) = %d, want 10", got)
	}
	c.Put(2, 2)
	c.Put(3, 3) // 1 vừa get/put nên 2 bị evict nếu 1 được refresh lúc update
	if got := c.Get(1); got != 10 {
		t.Fatalf("Get(1) after update = %d, want 10", got)
	}
	if got := c.Get(2); got != -1 {
		t.Fatalf("Get(2) = %d, want -1", got)
	}
}

func TestLRUCapacityOne(t *testing.T) {
	c := New(1)
	c.Put(1, 1)
	c.Put(2, 2)
	if got := c.Get(1); got != -1 {
		t.Fatalf("Get(1) = %d, want -1", got)
	}
	if got := c.Get(2); got != 2 {
		t.Fatalf("Get(2) = %d, want 2", got)
	}
}
