package morris_plus_counter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	cnt := New[uint8](0.05)

	for i := 0; i <= 1000; i++ {
		cnt.Inc()
	}

	result := cnt.Get()
	assert.GreaterOrEqual(t, result, uint64(750))
	assert.LessOrEqual(t, result, uint64(1500))
}
