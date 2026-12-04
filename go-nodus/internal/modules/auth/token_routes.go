package auth

import (
	"slices"
	"strings"
)

// tokenRoutes are the only routes a personal access token may call: the docs API and the list of workspaces
// (FRD-account). Every other route answers 403 to a token, so a route added later stays closed to tokens until it is
// listed here: forgetting fails closed, unlike a per-route "session only" mark. Keys are "METHOD route pattern".
var tokenRoutes = map[string]bool{
	"GET /workspaces":                                true,
	"GET /workspaces/:workspaceId/tree":              true,
	"POST /workspaces/:workspaceId/folders":          true,
	"POST /workspaces/:workspaceId/docs":             true,
	"GET /workspaces/:workspaceId/docs":              true,
	"POST /workspaces/:workspaceId/docs/import":      true,
	"POST /workspaces/:workspaceId/docs/export":      true,
	"GET /workspaces/:workspaceId/docs/autocomplete": true,
	"GET /folders/:id":                               true,
	"PATCH /folders/:id":                             true,
	"DELETE /folders/:id":                            true,
	"PATCH /folders/:id/move":                        true,
	"GET /folders/:id/export":                        true,
	"GET /docs/:id":                                  true,
	"PUT /docs/:id":                                  true,
	"DELETE /docs/:id":                               true,
	"PATCH /docs/:id/title":                          true,
	"PATCH /docs/:id/move":                           true,
	"GET /docs/:id/links":                            true,
	"GET /docs/:id/headings":                         true,
	"GET /docs/:id/export":                           true,
}

// AllowsToken reports whether a personal access token may call the route (Gin's route pattern, as FullPath gives it).
func AllowsToken(method string, routePath string) bool {
	return tokenRoutes[method+" "+routePath]
}

// TokenRoutes lists the routes open to tokens, sorted, for tests and documentation.
func TokenRoutes() []string {
	routes := make([]string, 0, len(tokenRoutes))
	for route := range tokenRoutes {
		routes = append(routes, route)
	}

	slices.SortFunc(routes, strings.Compare)

	return routes
}
