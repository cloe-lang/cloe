package http

import (
	"errors"
	"testing"

	"github.com/cloe-lang/cloe/src/lib/core"
	"github.com/stretchr/testify/assert"
)

func TestHTTPErrorWithPercentSign(t *testing.T) {
	assert.Equal(t, "HTTPError: 100%\n", httpError(errors.New("100%")).(*core.ErrorType).Error())
}
