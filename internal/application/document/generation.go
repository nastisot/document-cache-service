package document

import "sync"

type ownerGenerations struct {
	mu     sync.RWMutex
	values map[int64]uint64
}

func (g *ownerGenerations) Current(ownerID int64) uint64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.values[ownerID]
}

func (g *ownerGenerations) Increment(ownerID int64) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.values == nil {
		g.values = make(map[int64]uint64)
	}
	g.values[ownerID]++
}
