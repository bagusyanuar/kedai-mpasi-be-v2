package pagination_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/pagination"
)

func TestNew_ClampsAndNormalizes(t *testing.T) {
	tests := []struct {
		name      string
		page      int
		perPage   int
		sortOrder string
		want      pagination.Params
	}{
		{"defaults on zero", 0, 0, "", pagination.Params{Page: 1, PerPage: 20}},
		{"clamps max per page", 2, 500, "DESC", pagination.Params{Page: 2, PerPage: 100, SortOrder: "desc"}},
		{"drops invalid order", 3, 10, "sideways", pagination.Params{Page: 3, PerPage: 10}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, pagination.New(tt.page, tt.perPage, "", tt.sortOrder))
		})
	}
}

func TestParams_Offset(t *testing.T) {
	assert.Equal(t, 0, pagination.New(1, 20, "", "").Offset())
	assert.Equal(t, 40, pagination.New(3, 20, "", "").Offset())
	assert.Equal(t, 0, pagination.Params{}.Offset())
}
