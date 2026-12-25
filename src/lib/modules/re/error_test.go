package re

import (
	"errors"
	"testing"

	"github.com/cloe-lang/cloe/src/lib/core"
	"github.com/stretchr/testify/assert"
)

func TestRegexErrorWithPercentSign(t *testing.T) {
	assert.Equal(t, "RegexError: 100%\n", regexError(errors.New("100%")).(*core.ErrorType).Error())
}
