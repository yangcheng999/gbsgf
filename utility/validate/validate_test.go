package validate_test

import (
	"gbsgf/utility/validate"
	"testing"

	"github.com/gogf/gf/v2/test/gtest"
)

func TestIsEmail(t *testing.T) {
	b := validate.IsEmail("QTT123456@163.com")
	gtest.Assert(true, b)
}
