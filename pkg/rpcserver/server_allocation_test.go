//go:build !race

package rpcserver_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestServerAllocations ensures that buffers for headers, parameters
// and return values are reused. With the race detector enabled,
// sync.Pool intentionally discards objects.
func TestServerAllocations(t *testing.T) {
	const count = 10000
	rw := &repeatingReader{
		request:  newCall(1, 1, writeReadCompound, 1<<20),
		count:    count,
		answered: make(chan struct{}, 1),
	}
	rw.answered <- struct{}{}
	server := newBenchmarkServer()

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	require.NoError(t, server.HandleConnection(rw, rw))
	runtime.ReadMemStats(&after)
	require.Less(t, (after.TotalAlloc-before.TotalAlloc)/count, uint64(1024))
	require.LessOrEqual(t, (after.Mallocs-before.Mallocs)/count, uint64(10))
}
