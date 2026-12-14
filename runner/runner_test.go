//go:build validor_runner

package runner

import (
	"flag"
	"fmt"
	"os"
	"testing"

	validor "github.com/cloudnationhq/az-cn-go-validor"
)

var mode = flag.String("mode", "single", "Which examples to run: single (the ones in -example), parallel, sequential or local (all examples)")

func TestMain(m *testing.M) {
	flag.Parse()
	if err := applyDefaults(flag.CommandLine, *mode); err != nil {
		fmt.Fprintln(os.Stderr, "validor:", err)
		os.Exit(2)
	}
	os.Exit(m.Run())
}

func TestApplyNoError(t *testing.T) {
	validor.TestApplyNoError(t)
}

func TestApplyAllParallel(t *testing.T) {
	validor.TestApplyAllParallel(t)
}

func TestApplyAllSequential(t *testing.T) {
	validor.TestApplyAllSequential(t)
}

func TestApplyAllLocal(t *testing.T) {
	validor.TestApplyAllLocal(t)
}
