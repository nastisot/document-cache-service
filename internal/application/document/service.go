package document

import (
	"log/slog"

	"golang.org/x/sync/singleflight"
)

type Service struct {
	documents      DocumentRepository
	users          UserLookup
	storage        FileStorage
	maxFileSize    int64
	maxJSONSize    int64
	logger         *slog.Logger
	caches         Caches
	generations    ownerGenerations
	listFlight     singleflight.Group
	metadataFlight singleflight.Group
	contentFlight  singleflight.Group
	locks          documentLocks
}

func NewService(documents DocumentRepository, users UserLookup, storage FileStorage, maxFileSize int64, maxJSONSize int64) *Service {
	return &Service{
		documents:   documents,
		users:       users,
		storage:     storage,
		maxFileSize: maxFileSize,
		maxJSONSize: maxJSONSize,
		logger:      slog.Default(),
	}
}

func (s *Service) SetLogger(logger *slog.Logger) {
	if logger != nil {
		s.logger = logger
	}
}

func (s *Service) SetCaches(caches Caches) {
	s.caches = caches
}
