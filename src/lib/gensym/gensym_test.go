package gensym

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenSym(t *testing.T) {
	assert.Equal(t, "$0", GenSym())
	assert.Equal(t, "$1", GenSym())
	assert.Equal(t, "$2", GenSym())
}

func TestGenSymAtomicity(t *testing.T) {
	const n = 1024

	c := make(chan string, n)
	wg := sync.WaitGroup{}

	for range n {
		wg.Go(func() {
			c <- GenSym()
		})
	}

	wg.Wait()
	close(c)

	m := make(map[string]bool)

	for s := range c {
		m[s] = true
	}

	assert.Equal(t, n, len(m))
}
