// Package runner lets module repositories run validor without a Go test
// module of their own. Its tests live behind the validor_runner build tag,
// so `go test ./...` in this repository never deploys anything.
//
// Build and run it from a module root:
//
//	dir=$(go mod download -json github.com/cloudnationhq/az-cn-go-validor@<version> | jq -r .Dir)
//	go test -C "$dir/runner" -tags validor_runner -c -o validor.test .
//	./validor.test -example default
package runner

import (
	"flag"
	"fmt"
)

const (
	defaultExamplesPath = "examples"
	defaultTimeout      = "60m"
)

var testsByMode = map[string]string{
	"single":     "TestApplyNoError",
	"parallel":   "TestApplyAllParallel",
	"sequential": "TestApplyAllSequential",
	"local":      "TestApplyAllLocal",
}

// testPattern returns the -test.run pattern for a mode.
func testPattern(mode string) (string, error) {
	name, ok := testsByMode[mode]
	if !ok {
		return "", fmt.Errorf("unknown mode %q: use single, parallel, sequential or local", mode)
	}
	return "^" + name + "$", nil
}

// applyDefaults sets the flags the user did not pass. The runner is started
// from the module root, so examples live in ./examples, and deployments need
// a longer timeout than go test's 10 minutes.
func applyDefaults(fs *flag.FlagSet, mode string) error {
	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	pattern, err := testPattern(mode)
	if err != nil {
		return err
	}
	defaults := []struct{ name, value string }{
		{"examples-path", defaultExamplesPath},
		{"test.timeout", defaultTimeout},
		{"test.v", "true"},
		{"test.run", pattern},
	}
	for _, d := range defaults {
		if passed[d.name] {
			continue
		}
		if err := fs.Set(d.name, d.value); err != nil {
			return fmt.Errorf("set -%s: %w", d.name, err)
		}
	}
	return nil
}
