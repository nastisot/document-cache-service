package domain

import "time"

type Document struct {
	ID           string
	OwnerID      int64
	Name         string
	MIMEType     string
	IsPublic     bool
	JSONData     []byte
	StorageKey   *string
	FileSize     *int64
	CreatedAt    time.Time
	GrantedUsers []int64
}

func (d Document) HasFile() bool {
	return d.StorageKey != nil
}

func (d Document) CanRead(userID int64) bool {
	if d.OwnerID == userID || d.IsPublic {
		return true
	}

	for _, grantedUserID := range d.GrantedUsers {
		if grantedUserID == userID {
			return true
		}
	}

	return false
}

func (d Document) CanDelete(userID int64) bool {
	return d.OwnerID == userID
}
