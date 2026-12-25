package json

import (
	"errors"
	"testing"

	"github.com/cloe-lang/cloe/src/lib/core"
	"github.com/stretchr/testify/assert"
)

func TestJSONErrorWithPercentSign(t *testing.T) {
	assert.Equal(t, "JSONError: 100%\n", jsonError(errors.New("100%")).(*core.ErrorType).Error())
}
