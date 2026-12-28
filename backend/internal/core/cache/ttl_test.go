package cache

import (
	"testing"
	"time"
)

func TestTTL(t *testing.T) {
	c := NewTTL[string, int](time.Hour)
	if _, ok := c.Get("a"); ok {
		t.Fatal("empty cache returned a value")
	}
	c.Put("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("get after put: %v %v", v, ok)
	}
	c.Clear()
	if _, ok := c.Get("a"); ok {
		t.Error("value survived Clear")
	}

	expired := NewTTL[string, int](0)
	expired.Put("a", 1)
	if _, ok := expired.Get("a"); ok {
		t.Error("value outlived a zero TTL")
	}
}

func TestTTLBoundsItsSize(t *testing.T) {
	c := NewTTL[int, int](time.Hour)
	for i := range maxEntries + 1 {
		c.Put(i, i)
	}
	if _, ok := c.Get(0); ok {
		t.Error("the cache grew past its limit")
	}
	if _, ok := c.Get(maxEntries); !ok {
		t.Error("the cache stopped accepting entries at its limit")
	}
}
