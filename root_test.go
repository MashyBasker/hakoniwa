package hakoniwa

import (
	"os"
	"testing"
)

// requireRoot skips the test when not root. In CI's root job,
// HAKONIWA_REQUIRE_ROOT=1 turns the skip into a failure, so a
// misconfigured job can't silently skip every kernel test.
func requireRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		return
	}
	if os.Getenv("HAKONIWA_REQUIRE_ROOT") == "1" {
		t.Fatal("HAKONIWA_REQUIRE_ROOT=1 but not running as root")
	}
	t.Skip("hakoniwa needs root: run go test -exec sudo")
}

func TestRunsAsRoot(t *testing.T) {
	requireRoot(t)
}

