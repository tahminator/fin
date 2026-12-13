package metrics

import "strings"

const repositoryPackage = "github.com/tahminator/fin/internal/repository/postgres."

type Route string

const RouteUnmatched Route = "unmatched"

func RouteOf(pattern string) Route {
	if pattern == "" {
		return RouteUnmatched
	}

	return Route(pattern)
}

func (r Route) String() string {
	return string(r)
}

type RepositoryMethod string

const RepositoryMethodOther RepositoryMethod = "other"

func (m RepositoryMethod) String() string {
	return string(m)
}

func repositoryMethodOf(function string) (RepositoryMethod, bool) {
	rest, ok := strings.CutPrefix(function, repositoryPackage)
	if !ok {
		return "", false
	}

	parts := strings.Split(rest, ".")
	if len(parts) < 2 || strings.HasPrefix(parts[1], "func") {
		return "", false
	}

	receiver := strings.TrimSuffix(strings.TrimPrefix(parts[0], "(*"), ")")

	return RepositoryMethod(receiver + "." + parts[1]), true
}
