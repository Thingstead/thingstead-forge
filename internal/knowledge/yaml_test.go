package knowledge

import (
	"strings"
	"testing"
)

// The closed decision schema is shallower and smaller than the parser limits.
// Exercise the profile before applying field validation.
func TestProfileLimits(t *testing.T) {
	for n := 16; n <= 17; n++ {
		data := strings.Repeat("[", n) + "x" + strings.Repeat("]", n)
		if (parse([]byte(data)) != nil) != (n == 16) {
			t.Errorf("depth %d", n)
		}
	}
	for n := 256; n <= 257; n++ {
		// Count the document, sequence and each scalar.
		data := "[" + strings.Repeat("x,", n-2) + "]"
		if (parse([]byte(data)) != nil) != (n == 256) {
			t.Errorf("nodes %d", n)
		}
	}
}
