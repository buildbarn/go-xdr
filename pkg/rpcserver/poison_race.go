//go:build race

package rpcserver

// poison overwrites a buffer that is about to be reused. This makes it
// likely that tests fail if services hold on to data that needed to be
// cloned.
func poison(b []byte) {
	b = b[:cap(b)]
	for i := range b {
		b[i] = 0xa5
	}
}
