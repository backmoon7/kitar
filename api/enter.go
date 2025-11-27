package api

import "imgindex/api/generate_api"

type Api struct {
	GenerateApi generate_api.GenerateApi
}

var App = Api{}
