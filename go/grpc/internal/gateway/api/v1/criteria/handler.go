package criteria

import (
	"encoding/json"
	"net/http"

	scorerv1 "grpc/gen/scorer/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type handler struct{ scorer scorerv1.ScorerClient }

func NewHandler(client scorerv1.ScorerClient) http.HandlerFunc {
	h := &handler{scorer: client}
	return h.getCriteria
}

func (h *handler) getCriteria(w http.ResponseWriter, r *http.Request) {
	response, err := h.scorer.ListCriteria(r.Context(), &scorerv1.ListCriteriaRequest{})
	if err != nil {
		code, message := http.StatusBadGateway, "scorer request failed"
		switch status.Code(err) {
		case codes.Unavailable, codes.DeadlineExceeded:
			code, message = http.StatusServiceUnavailable, "scorer is unavailable"
		case codes.InvalidArgument:
			code, message = http.StatusBadRequest, status.Convert(err).Message()
		}
		writeJSON(w, code, map[string]string{"error": message})
		return
	}

	result := ListCriteriaResponse{Criteria: make([]Criterion, 0, len(response.GetCriteria()))}
	for _, item := range response.GetCriteria() {
		result.Criteria = append(result.Criteria, Criterion{Name: item.GetName(), Description: item.GetDescription()})
	}
	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
