package gormscope

import (
	"gorm.io/gorm"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/pagination"
)

// Paginate returns a GORM scope applying OFFSET and LIMIT from pagination params.
func Paginate(p pagination.Params) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(p.Offset()).Limit(p.Limit())
	}
}

// Sort returns a GORM ordering scope.
//
// allowed maps client sort keys (p.SortBy) to trusted SQL column expressions,
// e.g. {"name": "name", "newest": "created_at"}. GORM does not parameterize
// ORDER BY, so only whitelisted columns ever reach SQL. When SortBy is empty
// or not whitelisted, defaultSort (e.g. "created_at DESC") is applied.
// The direction defaults to ASC when p.SortOrder is empty.
func Sort(p pagination.Params, defaultSort string, allowed map[string]string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		column, ok := allowed[p.SortBy]
		if p.SortBy == "" || !ok || column == "" {
			if defaultSort == "" {
				return db
			}
			return db.Order(defaultSort)
		}

		direction := "ASC"
		if p.SortOrder == pagination.OrderDesc {
			direction = "DESC"
		}
		return db.Order(column + " " + direction)
	}
}
