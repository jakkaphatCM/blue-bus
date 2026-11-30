package engine

// Pagination describes one page of a list response.
type Pagination struct {
	Total        int64  `json:"total"`
	PreviousPage *int64 `json:"previousPage"`
	CurrentPage  int64  `json:"currentPage"`
	NextPage     *int64 `json:"nextPage"`
	LastPage     *int64 `json:"lastPage"`
	PerPage      int64  `json:"perPage"`
}

// NewPagination computes pagination for a 1-based page.
// previousPage/nextPage/lastPage are null when they do not exist.
func NewPagination(page, perPage, total int64) Pagination {
	if page < 1 {
		page = 1
	}
	p := Pagination{Total: total, CurrentPage: page, PerPage: perPage}
	if total <= 0 || perPage <= 0 {
		return p
	}
	last := (total + perPage - 1) / perPage
	p.LastPage = &last
	if page > 1 {
		prev := min(page-1, last)
		p.PreviousPage = &prev
	}
	if page < last {
		next := page + 1
		p.NextPage = &next
	}
	return p
}

// Offset returns the row offset for a 1-based page.
func Offset(page, perPage int64) int64 {
	if page < 1 {
		return 0
	}
	return (page - 1) * perPage
}
