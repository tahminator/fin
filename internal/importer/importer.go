package importer

import (
	"io"
	"strings"

	"github.com/tahminator/fin/internal/domain"
)

type Parser interface {
	Format() domain.ImportFormat
	Institution() string
	Supports(connection domain.Connection) bool
	Parse(r io.Reader) ([]domain.ImportedRow, error)
}

type Registry struct {
	parsers []Parser
}

func NewRegistry(parsers ...Parser) Registry {
	return Registry{parsers: parsers}
}

func Default() Registry {
	return NewRegistry(TDBank{})
}

func (r Registry) For(connection domain.Connection) (Parser, bool) {
	for _, parser := range r.parsers {
		if parser.Supports(connection) {
			return parser, true
		}
	}

	return nil, false
}

func matchesInstitution(connection domain.Connection, ids []string, names []string) bool {
	if connection.InstitutionID != nil {
		for _, id := range ids {
			if *connection.InstitutionID == id {
				return true
			}
		}
	}

	if connection.InstitutionName != nil {
		name := strings.TrimSpace(*connection.InstitutionName)

		for _, candidate := range names {
			if strings.EqualFold(name, candidate) {
				return true
			}
		}
	}

	return false
}
