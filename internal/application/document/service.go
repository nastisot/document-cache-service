package document

type Service struct {
	documents   DocumentRepository
	users       UserLookup
	storage     FileStorage
	maxFileSize int64
	maxJSONSize int64
}

func NewService(documents DocumentRepository, users UserLookup, storage FileStorage, maxFileSize int64, maxJSONSize int64) *Service {
	return &Service{
		documents:   documents,
		users:       users,
		storage:     storage,
		maxFileSize: maxFileSize,
		maxJSONSize: maxJSONSize,
	}
}
