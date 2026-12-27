package document

import "log/slog"

type Service struct {
	documents   DocumentRepository
	users       UserLookup
	storage     FileStorage
	maxFileSize int64
	maxJSONSize int64
	logger      *slog.Logger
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
