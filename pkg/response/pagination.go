package response

import (
	"math"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/pagination"
)

// PaginationMeta carries pagination numbers and totals.
type PaginationMeta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalData  int64 `json:"total_data"`
	TotalPages int   `json:"total_pages"`
}

// Meta carries extensible metadata alongside list data (pagination, aggregations, summaries).
type Meta struct {
	Pagination *PaginationMeta `json:"pagination,omitempty"`
	Summary    any             `json:"summary,omitempty"`
}

// NewMeta computes total pages from total rows and limit, returning a nested Meta instance.
func NewMeta(page, perPage int, totalData int64) *Meta {
	totalPages := 0
	if perPage > 0 {
		totalPages = int(math.Ceil(float64(totalData) / float64(perPage)))
	}
	return &Meta{
		Pagination: &PaginationMeta{
			Page:       page,
			PerPage:    perPage,
			TotalData:  totalData,
			TotalPages: totalPages,
		},
	}
}

// NewMetaFromParams builds Meta from parsed pagination params and a total row count.
func NewMetaFromParams(p pagination.Params, totalData int64) *Meta {
	return NewMeta(p.Page, p.PerPage, totalData)
}

// WithSummary attaches arbitrary summary/aggregation metrics to the Meta object.
func (m *Meta) WithSummary(summary any) *Meta {
	m.Summary = summary
	return m
}

// ParsePagination reads page, per_page (alias limit), sort_by (alias sort), and
// sort_order (alias order) from the query string with safe defaults and limits.
//
// SortBy is a raw client key: repositories MUST map it through a whitelist
// (gormscope.Sort) before it reaches SQL.
func ParsePagination(c fiber.Ctx) pagination.Params {
	page := fiber.Query(c, "page", pagination.DefaultPage)

	perPage := fiber.Query(c, "per_page", 0)
	if perPage == 0 {
		perPage = fiber.Query(c, "limit", pagination.DefaultPerPage)
	}

	sortBy := fiber.Query(c, "sort_by", "")
	if sortBy == "" {
		sortBy = fiber.Query(c, "sort", "")
	}

	sortOrder := fiber.Query(c, "sort_order", "")
	if sortOrder == "" {
		sortOrder = fiber.Query(c, "order", "")
	}

	return pagination.New(page, perPage, sortBy, sortOrder)
}
