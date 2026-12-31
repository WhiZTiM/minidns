package router

import (
	"net/http"
	"slices"

	"github.com/WhiZTiM/minidns/app/api"
)

// apiRoutes has every operation of the API. docs/dev-doc/API_ENDPOINTS.md says how to add one.
var apiRoutes = []api.Route{
	{
		Method:   http.MethodGet,
		Path:     "/openapi.json",
		Handler:  api.NewDescriptionHandler(),
		IsPublic: true,
		ServedBy: api.ServedByReceiver, // Another version of minidns may run on the primary.
	},
}

// APIRoutes returns every operation of the API, so that a test can compare them with the description.
func APIRoutes() []api.Route { return slices.Clone(apiRoutes) }
