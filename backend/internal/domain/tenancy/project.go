package tenancy

import (
	"errors"

	"github.com/google/uuid"
	"github.com/samber/lo"
)

var ErrInvalidProject = errors.New("invalid project")

type Project struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	Kind     string
	Language string
	Currency string
}

func ParseKind(kind string) (string, error) {
	if kind == "production" || kind == "development" {
		return kind, nil
	}
	return "", ErrInvalidProject
}

func ParseLanguage(language string) (string, error) {
	if lo.Contains([]string{"ja", "en"}, language) {
		return language, nil
	}
	return "", ErrInvalidProject
}

func ParseCurrency(currency string) (string, error) {
	if lo.Contains([]string{"JPY", "USD"}, currency) {
		return currency, nil
	}
	return "", ErrInvalidProject
}
