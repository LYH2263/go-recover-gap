package gaprecover_test
import ("testing"; "github.com/LYH2263/go-recover-gap/internal/gaprecover")
func TestDetectGap(t *testing.T) {
	if err := gaprecover.CheckContiguous([]int{1, 2, 4}); err != gaprecover.ErrGap {
		t.Fatalf("err=%v", err)
	}
}
