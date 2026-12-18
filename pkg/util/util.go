package util

import "github.com/zeebo/xxh3"

func NextPowerOf2(n uint64) uint64 {
	if n == 0 {
		return 1
	}
	if n > 1<<63 {
		return 1 << 63
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	n |= n >> 32
	return n + 1
}

func XXHash(data []byte, key uint64) uint64 {
	return xxh3.HashSeed(data, key)
}
