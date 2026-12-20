package core_http_response

type ListResponse[T any] struct {
	Items []T `json:"items"`
}

type PaginatedResponse[T any] struct {
	ListResponse[T]

	TotalCount int `json:"totalCount"`
	TotalPages int `json:"totalPages"`
}
