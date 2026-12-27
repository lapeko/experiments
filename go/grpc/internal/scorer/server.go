package scorer

import (
	"context"
	"log"

	scorerv1 "grpc/gen/scorer/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	scorerv1.UnimplementedScorerServer
}

func NewServer() *Server { return &Server{} }

func (s *Server) ScoreIdea(_ context.Context, request *scorerv1.ScoreIdeaRequest) (*scorerv1.ScoreIdeaResponse, error) {
	log.Printf("received idea: title=%q reach=%d effort=%d", request.GetTitle(), request.GetReach(), request.GetEffort())
	if request.GetReach() < 1 || request.GetReach() > 10 {
		return nil, status.Errorf(codes.InvalidArgument, "reach must be between 1 and 10")
	}
	if request.GetEffort() < 1 || request.GetEffort() > 10 {
		return nil, status.Errorf(codes.InvalidArgument, "effort must be between 1 and 10")
	}

	score := request.GetReach() * 10 / request.GetEffort()
	verdict := "later"
	switch {
	case score >= 15:
		verdict = "take"
	case score < 5:
		verdict = "drop"
	}

	return &scorerv1.ScoreIdeaResponse{Score: score, Verdict: verdict}, nil
}

func (s *Server) ListCriteria(context.Context, *scorerv1.ListCriteriaRequest) (*scorerv1.ListCriteriaResponse, error) {
	return &scorerv1.ListCriteriaResponse{Criteria: []*scorerv1.Criterion{
		{Name: "Reach", Description: "How many users or customers the idea could affect, rated from 1 to 10."},
		{Name: "Effort", Description: "How much work the idea is expected to require, rated from 1 to 10."},
	}}, nil
}
