package gaprecover
import "errors"
var ErrGap = errors.New("segment gap")
func CheckContiguous(segments []int) error {
	if len(segments) == 0 { return nil }
	for i := 1; i < len(segments); i++ {
		if segments[i] != segments[i-1]+1 { return ErrGap }
	}
	return nil
}
