package walltrain

import "fmt"

func errorf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}
