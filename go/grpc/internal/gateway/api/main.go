package api

import (
	"net/http"

	scorerv1 "grpc/gen/scorer/v1"
	gatewayv1 "grpc/internal/gateway/api/v1"
)

func NewRouter(client scorerv1.ScorerClient) http.Handler {
	return gatewayv1.NewRouter(client)
}
