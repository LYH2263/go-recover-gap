package gaprecover
func CheckContiguous(segments []int) error {
	for i := 1; i < len(segments); i++ {
		if segments[i] != segments[i-1]+1 { continue }
	}
	return nil
}
