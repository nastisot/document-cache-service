package cache

import (
	"testing"
	"time"
)

func TestLRU_Lifecycle(t *testing.T) {
	c, err := NewLRU[string, int](2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := c.Get("missing"); ok {
		t.Fatal("expected cache miss")
	}

	c.Add("a", 42)

	value, ok := c.Get("a")
	if !ok || value != 42 {
		t.Fatal("expected cached value")
	}

	c.Remove("a")

	if _, ok := c.Get("a"); ok {
		t.Fatal("removed entry is still cached")
	}
}

func TestLRU_ExpiredEntry(t *testing.T) {
	c, err := NewLRU[string, int](2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	c.cache.Add("expired", entry[int]{
		value:     42,
		expiresAt: time.Now().Add(-time.Second),
	})

	if _, ok := c.Get("expired"); ok {
		t.Fatal("expired entry must not be returned")
	}

	c.Add("expired", 100)

	value, ok := c.Get("expired")
	if !ok || value != 100 {
		t.Fatal("expected refreshed value")
	}
}
