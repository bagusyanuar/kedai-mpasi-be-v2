// Package pagination holds framework-agnostic pagination and sorting parameters.
//
// It has zero dependencies on Fiber or GORM, so domain repository interfaces
// may reference pagination.Params without leaking infrastructure concerns.
// HTTP parsing lives in pkg/response (ParsePagination) and GORM scopes live in
// pkg/gormscope (Paginate, Sort).
package pagination

import "strings"

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

// Sort directions accepted in Params.SortOrder.
const (
	OrderAsc  = "asc"
	OrderDesc = "desc"
)

// Params holds clamped pagination and sorting options.
type Params struct {
	Page      int    `json:"page"`
	PerPage   int    `json:"per_page"`
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// New builds Params, clamping page/perPage to safe bounds and normalizing sortOrder.
func New(page, perPage int, sortBy, sortOrder string) Params {
	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	order := strings.ToLower(strings.TrimSpace(sortOrder))
	if order != OrderAsc && order != OrderDesc {
		order = ""
	}

	return Params{
		Page:      page,
		PerPage:   perPage,
		SortBy:    strings.TrimSpace(sortBy),
		SortOrder: order,
	}
}

// Default returns Params for the first page with the default page size.
func Default() Params {
	return New(DefaultPage, DefaultPerPage, "", "")
}

// Offset returns the SQL OFFSET value.
func (p Params) Offset() int {
	if p.Page < 1 {
		return 0
	}
	return (p.Page - 1) * p.PerPage
}

// Limit returns the SQL LIMIT value.
func (p Params) Limit() int {
	return p.PerPage
}
