package ideas

import (
	"encoding/json"
	"net/http"

	scorerv1 "grpc/gen/scorer/v1"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type handler struct{ scorer scorerv1.ScorerClient }

func NewRouter(client scorerv1.ScorerClient) chi.Router {
	r := chi.NewRouter()
	h := &handler{scorer: client}
	r.Post("/score", h.postScore)
	return r
}

func (h *handler) postScore(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var request ScoreIdeaRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	response, err := h.scorer.ScoreIdea(r.Context(), &scorerv1.ScoreIdeaRequest{
		Title: request.Title, Reach: request.Reach, Effort: request.Effort,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ScoreIdeaResponse{Score: response.GetScore(), Verdict: response.GetVerdict()})
}

func writeGRPCError(w http.ResponseWriter, err error) {
	switch status.Code(err) {
	case codes.InvalidArgument:
		writeError(w, http.StatusBadRequest, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		writeError(w, http.StatusServiceUnavailable, "scorer is unavailable")
	default:
		writeError(w, http.StatusBadGateway, "scorer request failed")
	}
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(value); err != nil {
	}
}
