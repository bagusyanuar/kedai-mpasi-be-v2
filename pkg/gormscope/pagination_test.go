package gormscope_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/gormscope"
	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/pagination"
)

type productModel struct {
	ID   string
	Name string
}

func (productModel) TableName() string { return "products" }

func dryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost dbname=dryrun"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)
	return db
}

func TestSortAndPaginate(t *testing.T) {
	allowed := map[string]string{"name": "name", "newest": "created_at"}

	tests := []struct {
		name   string
		params pagination.Params
		want   string
		vars   []any
	}{
		{"whitelisted desc", pagination.New(2, 10, "name", "desc"), `SELECT * FROM "products" ORDER BY name DESC LIMIT $1 OFFSET $2`, []any{10, 10}},
		{"whitelisted default asc", pagination.New(1, 10, "newest", ""), `SELECT * FROM "products" ORDER BY created_at ASC LIMIT $1`, []any{10}},
		{"non-whitelisted falls back", pagination.New(1, 5, "id; DROP TABLE users", "asc"), `SELECT * FROM "products" ORDER BY created_at DESC LIMIT $1`, []any{5}},
		{"empty sort falls back", pagination.New(1, 5, "", ""), `SELECT * FROM "products" ORDER BY created_at DESC LIMIT $1`, []any{5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rows []productModel
			stmt := dryRunDB(t).
				Scopes(gormscope.Sort(tt.params, "created_at DESC", allowed), gormscope.Paginate(tt.params)).
				Find(&rows).Statement
			assert.Equal(t, tt.want, stmt.SQL.String())
			assert.Equal(t, tt.vars, stmt.Vars)
		})
	}
}
