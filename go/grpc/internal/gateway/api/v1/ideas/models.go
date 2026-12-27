package ideas

type ScoreIdeaRequest struct {
	Title  string `json:"title"`
	Reach  int32  `json:"reach"`
	Effort int32  `json:"effort"`
}

type ScoreIdeaResponse struct {
	Score   int32  `json:"score"`
	Verdict string `json:"verdict"`
}
