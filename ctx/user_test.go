package ctx

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ugent-library/biblio-backoffice/backends"
	"github.com/ugent-library/biblio-backoffice/models"
	"github.com/ugent-library/biblio-backoffice/repositories"
)

func TestCurator(t *testing.T) {
	librarian := &models.Person{ID: "librarian", Active: true, Role: "admin"}
	other := &models.Person{ID: "other", Active: true, Role: "admin"}
	researcher := &models.Person{ID: "researcher", Active: true, Role: "user"}

	tests := []struct {
		name         string
		user         *models.Person
		role         string
		originalUser *models.Person
		want         *models.Person
	}{
		{"not logged in", nil, "", nil, nil},
		{"researcher", researcher, "user", nil, nil},
		{"librarian", librarian, "curator", nil, librarian},
		{"librarian in researcher role", librarian, "user", nil, librarian},
		{"librarian viewing as researcher", researcher, "user", librarian, librarian},
		{"librarian viewing as librarian", other, "user", librarian, librarian},
		{"no longer a librarian", other, "user", researcher, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := &Ctx{
				Config:       Config{Services: &backends.Services{Repo: &repositories.Repo{}}},
				User:         test.user,
				UserRole:     test.role,
				OriginalUser: test.originalUser,
			}
			require.Equal(t, test.want, c.Curator())
		})
	}
}
