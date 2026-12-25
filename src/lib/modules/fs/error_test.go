package fs

import (
	"errors"
	"testing"

	"github.com/cloe-lang/cloe/src/lib/core"
	"github.com/stretchr/testify/assert"
)

func TestFileSystemErrorWithPercentSign(t *testing.T) {
	assert.Equal(t, "FileSystemError: 100%\n", fileSystemError(errors.New("100%")).(*core.ErrorType).Error())
}
