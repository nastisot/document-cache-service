package domain

import "testing"

func TestDocument_CanRead(t *testing.T) {
	tests := []struct {
		name     string
		userID   int64
		isPublic bool
		want     bool
	}{
		{
			name:   "owner",
			userID: 1,
			want:   true,
		},
		{
			name:   "granted user",
			userID: 2,
			want:   true,
		},
		{
			name:   "unrelated user",
			userID: 3,
			want:   false,
		},
		{
			name:     "public document",
			userID:   3,
			isPublic: true,
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Document{
				OwnerID:      1,
				IsPublic:     tt.isPublic,
				GrantedUsers: []int64{2},
			}

			if got := doc.CanRead(tt.userID); got != tt.want {
				t.Errorf("CanRead() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDocument_CanDelete(t *testing.T) {
	doc := Document{
		OwnerID:      1,
		IsPublic:     true,
		GrantedUsers: []int64{2},
	}

	if !doc.CanDelete(1) {
		t.Error("owner must be allowed to delete document")
	}

	if doc.CanDelete(2) {
		t.Error("granted user must not delete document")
	}

	if doc.CanDelete(3) {
		t.Error("unrelated user must not delete document")
	}
}
