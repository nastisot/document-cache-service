package document

import "time"

type DocumentSummary struct {
	ID        string
	Name      string
	MIMEType  string
	HasFile   bool
	IsPublic  bool
	CreatedAt time.Time
	Grants    []string
}

type ListInput struct {
	ViewerID   int64
	OwnerLogin string
	Key        string
	Value      string
	Limit      int
}

type ListQuery struct {
	ViewerID int64
	OwnerID  int64
	Filter   DocumentFilter
	Limit    int
}

type FilterField string

const (
	FilterNone    FilterField = ""
	FilterID      FilterField = "id"
	FilterName    FilterField = "name"
	FilterMIME    FilterField = "mime"
	FilterPublic  FilterField = "public"
	FilterFile    FilterField = "file"
	FilterCreated FilterField = "created"
)

type DocumentFilter struct {
	Field FilterField
	Value any
}
