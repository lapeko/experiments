package v1

import (
	"grpc/internal/gateway/api/v1/criteria"
	"grpc/internal/gateway/api/v1/ideas"

	scorerv1 "grpc/gen/scorer/v1"

	"github.com/go-chi/chi/v5"
)

func NewRouter(client scorerv1.ScorerClient) chi.Router {
	r := chi.NewRouter()
	r.Mount("/ideas", ideas.NewRouter(client))
	r.Get("/criteria", criteria.NewHandler(client))
	return r
}
