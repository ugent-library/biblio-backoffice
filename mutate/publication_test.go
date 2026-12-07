package mutate

import (
	"errors"
	"strings"
	"testing"

	"github.com/ugent-library/biblio-backoffice/models"
)

func TestSetPublisher(t *testing.T) {
	p := &models.Publication{}

	publisher := "my-publisher"
	SetPublisher(p, []string{publisher})

	if p.Publisher != publisher {
		t.Errorf("expected publication.Publisher to be '%s', got '%s'", publisher, p.Publisher)
	}
}

func TestRemovePublisher(t *testing.T) {
	p := &models.Publication{Publisher: "my-publisher"}

	RemovePublisher(p, nil)

	if p.Publisher != "" {
		t.Errorf("expected publication.Publisher to be '', got '%s'", p.Publisher)
	}
}

func TestSetDOI(t *testing.T) {
	p := &models.Publication{}

	doi := "10.52521/kg.v23i1.16846 "
	if err := SetDOI(p, []string{doi}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantDOI := strings.TrimSpace(doi)
	if p.DOI != wantDOI {
		t.Errorf("expected publication.DOI to be '%s', got '%s'", wantDOI, p.DOI)
	}
}

func TestRemoveDOI(t *testing.T) {
	p := &models.Publication{DOI: "10.52521/kg.v23i1.16846 "}

	if err := RemoveDOI(p, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if p.DOI != "" {
		t.Errorf("expected publication.DOI to be '', got '%s'", p.DOI)
	}
}

func TestAddOrganization(t *testing.T) {
	orgs := map[string]*models.Organization{
		"CA20": {ID: "CA20"},
		"WE03": {ID: "WE03"},
	}
	add := AddOrganization(func(id string) (*models.Organization, error) {
		if org, ok := orgs[id]; ok {
			return org, nil
		}
		return nil, models.ErrNotFound
	})

	p := &models.Publication{}

	if err := add(p, []string{"CA20", "WE03", "CA20"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.RelatedOrganizations) != 2 {
		t.Errorf("expected 2 organizations, got %+v", p.RelatedOrganizations)
	}

	var argErr *ArgumentError
	if err := add(p, []string{"XX99"}); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for unknown organization, got %v", err)
	}
	if err := add(p, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing organization id, got %v", err)
	}
}

func TestRemoveOrganization(t *testing.T) {
	p := &models.Publication{}
	p.AddOrganization(&models.Organization{ID: "CA20"})
	p.AddOrganization(&models.Organization{ID: "WE03"})
	p.AddOrganization(&models.Organization{ID: "LW01"})

	if err := RemoveOrganization(p, []string{"CA20", "LW01"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.RelatedOrganizations) != 1 || p.RelatedOrganizations[0].OrganizationID != "WE03" {
		t.Errorf("expected only WE03 to remain, got %+v", p.RelatedOrganizations)
	}

	var argErr *ArgumentError
	if err := RemoveOrganization(p, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing organization id, got %v", err)
	}
}
