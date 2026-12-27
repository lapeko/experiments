package criteria

type Criterion struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ListCriteriaResponse struct {
	Criteria []Criterion `json:"criteria"`
}
