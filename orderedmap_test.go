package orderedmap_test

import (
	"testing"

	"github.com/mga135/orderedmap"
	"github.com/stretchr/testify/require"
)

func TestOrderedMap(t *testing.T) {
	t.Parallel()

	o := orderedmap.New[int, rune]()

	v, ok := o.Get(1)

	require.False(t, ok)
	require.Equal(t, rune(0), v)
	require.Equal(t, 0, o.Len())

	o.Set(1, '2')
	o.Set(1, '1')

	v, ok = o.Get(1)

	require.True(t, ok)
	require.Equal(t, '1', v)
	require.Equal(t, 1, o.Len())

	o.Set(2, '2')

	oldestKey, oldestValue, ok := o.Oldest()
	require.True(t, ok)
	require.Equal(t, 1, oldestKey)
	require.Equal(t, '1', oldestValue)
	require.Equal(t, 2, o.Len())

	o.Delete(1)

	oldestKey, oldestValue, ok = o.Oldest()
	require.True(t, ok)
	require.Equal(t, 2, oldestKey)
	require.Equal(t, '2', oldestValue)
	require.Equal(t, 1, o.Len())

	o.Delete(2)

	oldestKey, oldestValue, ok = o.Oldest()
	require.False(t, ok)
	require.Equal(t, 0, oldestKey)
	require.Equal(t, rune(0), oldestValue)
	require.Equal(t, 0, o.Len())

	o.Set(1, '1')
	o.Set(2, '2')

	o.MoveToFront(2)

	oldestKey, oldestValue, ok = o.Oldest()
	require.True(t, ok)
	require.Equal(t, 2, oldestKey)
	require.Equal(t, '2', oldestValue)

	o.MoveToBack(2)

	newestKey, newestValue, ok := o.Newest()
	require.True(t, ok)
	require.Equal(t, 2, newestKey)
	require.Equal(t, '2', newestValue)

	o.Set(1, '2')

	newestKey, newestValue, ok = o.Newest()
	require.True(t, ok)
	require.Equal(t, 1, newestKey)
	require.Equal(t, '2', newestValue)

	o.Delete(1)
	o.Delete(2)

	newestKey, newestValue, ok = o.Newest()
	require.False(t, ok)
	require.Equal(t, 0, newestKey)
	require.Equal(t, rune(0), newestValue)
}
