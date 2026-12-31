//go:build !race

package rpcserver

func poison(b []byte) {}
