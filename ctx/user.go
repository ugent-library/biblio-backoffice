package ctx

import (
	"net/http"

	"github.com/ugent-library/biblio-backoffice/models"
	"github.com/ugent-library/httperror"
)

func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := Get(r)

		if c.User == nil {
			c.HandleError(w, r, httperror.Unauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func RequireCurator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := Get(r)

		if c.User == nil {
			c.HandleError(w, r, httperror.Unauthorized)
			return
		}

		if !c.Repo.CanCurate(c.User) {
			c.HandleError(w, r, httperror.Forbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// the curator who is really logged in, also when viewing as another user
func (c *Ctx) Curator() *models.Person {
	u := c.User
	if c.OriginalUser != nil {
		u = c.OriginalUser
	}
	if u == nil || !c.Repo.CanCurate(u) {
		return nil
	}
	return u
}

func RequireCuratorOrViewingAs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := Get(r)

		if c.Curator() == nil {
			c.HandleError(w, r, httperror.Forbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
