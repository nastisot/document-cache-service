package document

import (
	"sync"

	"github.com/google/uuid"
)

const documentLockCount = 256

type documentLocks struct {
	locks [documentLockCount]sync.RWMutex
}

func (l *documentLocks) forID(id uuid.UUID) *sync.RWMutex {
	return &l.locks[id[0]]
}
