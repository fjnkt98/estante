package tenancy

import (
	"context"
	"errors"

	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
)

var ErrSlugExhausted = errors.New("tenant slug exhausted")

type Store interface {
	ListBySubject(ctx context.Context, subject string) ([]tenancydomain.Membership, error)
	SlugExists(ctx context.Context, slug string) (bool, error)
	CreateTenant(ctx context.Context, tenantID uuid.UUID, slug, name, ownerSub string) error
	CreateProject(ctx context.Context, project tenancydomain.Project) error
}

type Tenancy struct {
	repo Store
	ids  ids.Source
}

func New(repo Store, idSrc ids.Source) *Tenancy {
	return &Tenancy{repo: repo, ids: idSrc}
}

type Me struct {
	Subject     string
	Memberships []tenancydomain.Membership
}

type CreatedTenant struct {
	ID   uuid.UUID
	Slug string
	Name string
	Role string
}

func (c *Tenancy) GetMe(ctx context.Context, subject string) (Me, error) {
	memberships, err := c.repo.ListBySubject(ctx, subject)
	if err != nil {
		return Me{}, err
	}
	return Me{Subject: subject, Memberships: memberships}, nil
}

func (c *Tenancy) CreateTenant(ctx context.Context, subject, name string) (CreatedTenant, error) {
	name, err := tenancydomain.NormalizeName(name)
	if err != nil {
		return CreatedTenant{}, err
	}
	id := c.ids.New()
	base := tenancydomain.SlugFromName(name)
	if base == "" {
		base = tenancydomain.FallbackSlug(id)
	}
	slug, err := c.availableSlug(ctx, base)
	if err != nil {
		return CreatedTenant{}, err
	}
	if err := c.repo.CreateTenant(ctx, id, slug, name, subject); err != nil {
		return CreatedTenant{}, err
	}
	return CreatedTenant{ID: id, Slug: slug, Name: name, Role: "owner"}, nil
}

func (c *Tenancy) CreateProject(ctx context.Context, tenantID uuid.UUID, kind, language, currency string) (tenancydomain.Project, error) {
	kind, err := tenancydomain.ParseKind(kind)
	if err != nil {
		return tenancydomain.Project{}, err
	}
	language, err = tenancydomain.ParseLanguage(language)
	if err != nil {
		return tenancydomain.Project{}, err
	}
	currency, err = tenancydomain.ParseCurrency(currency)
	if err != nil {
		return tenancydomain.Project{}, err
	}
	project := tenancydomain.Project{
		ID:       c.ids.New(),
		TenantID: tenantID,
		Kind:     kind,
		Language: language,
		Currency: currency,
	}
	if err := c.repo.CreateProject(ctx, project); err != nil {
		return tenancydomain.Project{}, err
	}
	return project, nil
}

func (c *Tenancy) availableSlug(ctx context.Context, base string) (string, error) {
	for n := 1; n <= 50; n++ {
		slug := tenancydomain.SlugCandidate(base, n)
		exists, err := c.repo.SlugExists(ctx, slug)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
	}
	return "", ErrSlugExhausted
}
