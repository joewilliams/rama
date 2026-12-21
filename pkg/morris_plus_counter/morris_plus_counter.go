package morris_plus_counter

import (
	"math"
	"math/rand"
)

// inspired by:
// * https://alexkassil.github.io/2020/12/11/Counting-with-less-Bits.html
// * https://github.com/redis/redis/issues/7943
// * https://arxiv.org/abs/2010.02116

const (
	alpha = 0.01
)

type Unsigned interface {
	~uint8 | ~uint16 | ~uint32
}

type Counter[T Unsigned] struct {
	x T
}

func New[T Unsigned]() Counter[T] {
	return Counter[T]{
		x: 0,
	}
}

func (c *Counter[T]) Get() uint64 {
	bits := size(c.x)

	if c.x <= T(bits) {
		return uint64(c.x)
	}

	return uint64(1 / float64(alpha) * (math.Pow(1+float64(alpha), float64(c.x)) - 1))
}

func (c *Counter[T]) Inc() error {
	// maybe one day:
	// https://github.com/golang/go/issues/29982
	// https://github.com/golang/go/issues/40168
	bits := size(c.x)

	if c.x < T(bits) {
		c.x++
		return nil
	}

	// uniformly random float: https://github.com/golang/go/issues/12290
	uniformRand := float64(rand.Int63()>>10) * (1.0 / 9007199254740992.0)

	if c.x < T(2>>bits)-1 && uniformRand < 1/math.Pow(1+float64(alpha), float64(c.x)) {
		c.x++
	}

	return nil
}

func (c *Counter[T]) Reset() {
	c.x = 0
}

const (
	BitsUint8  = 8
	BitsUint16 = 16
	BitsUint32 = 32
)

func size[T Unsigned](x T) int {
	switch any(x).(type) {
	case uint8:
		return BitsUint8
	case uint16:
		return BitsUint16
	default:
		return BitsUint32
	}
}
