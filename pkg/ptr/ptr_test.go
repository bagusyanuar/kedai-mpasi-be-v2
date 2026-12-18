package ptr_test

import (
	"testing"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/ptr"
	"github.com/stretchr/testify/assert"
)

func TestPtrHelpers(t *testing.T) {
	p := ptr.Ptr("hello")
	assert.NotNil(t, p)
	assert.Equal(t, "hello", *p)

	assert.Equal(t, "hello", ptr.ValOrDefault(p, "default"))
	assert.Equal(t, "default", ptr.ValOrDefault[string](nil, "default"))
	assert.Equal(t, "", ptr.Val[string](nil))
	assert.Equal(t, "hello", ptr.Val(p))

	var nilSlice []string
	empty := ptr.EmptySlice(nilSlice)
	assert.NotNil(t, empty)
	assert.Empty(t, empty)

	ensured := ptr.EnsureNonNilSlice(nilSlice)
	assert.Equal(t, []string{}, ensured)

	assert.True(t, ptr.Equal[int](nil, nil))
	assert.False(t, ptr.Equal(ptr.Ptr(1), nil))
	assert.True(t, ptr.Equal(ptr.Ptr(5), ptr.Ptr(5)))
}
