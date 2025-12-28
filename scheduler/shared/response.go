package shared

type PaginatedResponse struct {
	Pages  int64       `json:"pages"`
	Next   string      `json:"next"`
	Result interface{} `json:"result"`
}
