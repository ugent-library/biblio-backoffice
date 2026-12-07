package mutate

import (
	"errors"
	"slices"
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

func TestAddProject(t *testing.T) {
	projects := map[string]*models.Project{
		"P1": {ID: "P1"},
		"P2": {ID: "P2"},
	}
	add := AddProject(func(id string) (*models.Project, error) {
		if project, ok := projects[id]; ok {
			return project, nil
		}
		return nil, models.ErrNotFound
	})

	p := &models.Publication{}

	if err := add(p, []string{"P1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := add(p, []string{"P1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.RelatedProjects) != 1 || p.RelatedProjects[0].ProjectID != "P1" {
		t.Errorf("expected only project P1, got %+v", p.RelatedProjects)
	}

	var argErr *ArgumentError
	if err := add(p, []string{"XX99"}); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for unknown project, got %v", err)
	}
	if err := add(p, []string{"P1", "P2"}); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for more than one project id, got %v", err)
	}
	if err := add(p, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing project id, got %v", err)
	}
}

func TestRemoveProject(t *testing.T) {
	p := &models.Publication{}
	p.AddProject(&models.Project{ID: "P1"})
	p.AddProject(&models.Project{ID: "P2"})

	if err := RemoveProject(p, []string{"P1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.RelatedProjects) != 1 || p.RelatedProjects[0].ProjectID != "P2" {
		t.Errorf("expected only project P2 to remain, got %+v", p.RelatedProjects)
	}

	var argErr *ArgumentError
	if err := RemoveProject(p, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing project id, got %v", err)
	}
}

// TestSetStringField covers the mutators that set a single string field.
func TestSetStringField(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.Publication, []string) error
		get    func(*models.Publication) string
	}{
		{"SetClassification", SetClassification, func(p *models.Publication) string { return p.Classification }},
		{"SetVABBType", SetVABBType, func(p *models.Publication) string { return p.VABBType }},
		{"SetVABBID", SetVABBID, func(p *models.Publication) string { return p.VABBID }},
		{"SetStatus", SetStatus, func(p *models.Publication) string { return p.Status }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &models.Publication{}

			if err := tt.mutate(p, []string{"value"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tt.get(p); got != "value" {
				t.Errorf("expected 'value', got '%s'", got)
			}

			var argErr *ArgumentError
			if err := tt.mutate(p, nil); !errors.As(err, &argErr) {
				t.Errorf("expected ArgumentError for missing value, got %v", err)
			}
			if err := tt.mutate(p, []string{"a", "b"}); !errors.As(err, &argErr) {
				t.Errorf("expected ArgumentError for more than one value, got %v", err)
			}
		})
	}
}

// TestSetBoolField covers the mutators that take 'true' or 'false'.
func TestSetBoolField(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.Publication, []string) error
		get    func(*models.Publication) bool
	}{
		{"SetVABBApproved", SetVABBApproved, func(p *models.Publication) bool { return p.VABBApproved }},
		{"SetLocked", SetLocked, func(p *models.Publication) bool { return p.Locked }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &models.Publication{}

			if err := tt.mutate(p, []string{"true"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.get(p) {
				t.Error("expected true, got false")
			}

			if err := tt.mutate(p, []string{"false"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.get(p) {
				t.Error("expected false, got true")
			}

			var argErr *ArgumentError
			if err := tt.mutate(p, []string{"yes"}); !errors.As(err, &argErr) {
				t.Errorf("expected ArgumentError for invalid value, got %v", err)
			}
			if err := tt.mutate(p, nil); !errors.As(err, &argErr) {
				t.Errorf("expected ArgumentError for missing value, got %v", err)
			}
		})
	}
}

// TestAddRemoveListField covers the add_ and remove_ mutators for list fields.
func TestAddRemoveListField(t *testing.T) {
	tests := []struct {
		name   string
		add    func(*models.Publication, []string) error
		remove func(*models.Publication, []string) error
		get    func(*models.Publication) []string
	}{
		{"Keyword", AddKeyword, RemoveKeyword, func(p *models.Publication) []string { return p.Keyword }},
		{"VABBYear", AddVABBYear, nil, func(p *models.Publication) []string { return p.VABBYear }},
		{"ReviewerTag", AddReviewerTag, RemoveReviewerTag, func(p *models.Publication) []string { return p.ReviewerTags }},
		{"ISBN", AddISBN, RemoveISBN, func(p *models.Publication) []string { return p.ISBN }},
		{"EISBN", AddEISBN, RemoveEISBN, func(p *models.Publication) []string { return p.EISBN }},
		{"ISSN", AddISSN, RemoveISSN, func(p *models.Publication) []string { return p.ISSN }},
		{"EISSN", AddEISSN, RemoveEISSN, func(p *models.Publication) []string { return p.EISSN }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &models.Publication{}

			if err := tt.add(p, []string{"a", "b"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// existing values are not added twice
			if err := tt.add(p, []string{"b", "c"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tt.get(p); !slices.Equal(got, []string{"a", "b", "c"}) {
				t.Errorf("expected [a b c], got %v", got)
			}

			if tt.remove == nil {
				return
			}
			if err := tt.remove(p, []string{"a", "c", "x"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tt.get(p); !slices.Equal(got, []string{"b"}) {
				t.Errorf("expected [b], got %v", got)
			}
		})
	}
}

func TestSetJournalTitleAndAbbreviation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.Publication, []string) error
		get    func(*models.Publication) string
	}{
		{"SetJournalTitle", SetJournalTitle, func(p *models.Publication) string { return p.Publication }},
		{"SetJournalAbbreviation", SetJournalAbbreviation, func(p *models.Publication) string { return p.PublicationAbbreviation }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &models.Publication{Type: "journal_article"}

			if err := tt.mutate(p, []string{"Nature"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tt.get(p); got != "Nature" {
				t.Errorf("expected 'Nature', got '%s'", got)
			}

			var argErr *ArgumentError
			if err := tt.mutate(p, nil); !errors.As(err, &argErr) {
				t.Errorf("expected ArgumentError for missing value, got %v", err)
			}
			if err := tt.mutate(&models.Publication{Type: "book"}, []string{"Nature"}); !errors.As(err, &argErr) {
				t.Errorf("expected ArgumentError for publication that is not a journal article, got %v", err)
			}
		})
	}
}

func TestSetExternalField(t *testing.T) {
	p := &models.Publication{}

	if err := SetExternalField(p, []string{"key", "a", "b"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := p.ExternalFields.GetAll("key"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("expected [a b], got %v", got)
	}

	// values are replaced, not appended
	if err := SetExternalField(p, []string{"key", "c"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := p.ExternalFields.GetAll("key"); !slices.Equal(got, []string{"c"}) {
		t.Errorf("expected [c], got %v", got)
	}

	var argErr *ArgumentError
	if err := SetExternalField(p, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing key, got %v", err)
	}
	if err := SetExternalField(p, []string{"key"}); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing values, got %v", err)
	}
}

func TestSetWOSID(t *testing.T) {
	tests := map[string]string{
		"000123456789":     "000123456789",
		" 000123456789 ":   "000123456789",
		"ISI:000123456789": "000123456789",
		"WOS:000123456789": "000123456789",
	}

	for in, want := range tests {
		p := &models.Publication{}
		if err := SetWOSID(p, []string{in}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.WOSID != want {
			t.Errorf("SetWOSID(%q): expected '%s', got '%s'", in, want, p.WOSID)
		}
	}

	var argErr *ArgumentError
	if err := SetWOSID(&models.Publication{}, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing wos id, got %v", err)
	}
}

func TestSetWOSType(t *testing.T) {
	p := &models.Publication{}

	if err := SetWOSType(p, []string{" Article "}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.WOSType != "Article" {
		t.Errorf("expected 'Article', got '%s'", p.WOSType)
	}

	var argErr *ArgumentError
	if err := SetWOSType(p, nil); !errors.As(err, &argErr) {
		t.Errorf("expected ArgumentError for missing wos type, got %v", err)
	}
}
