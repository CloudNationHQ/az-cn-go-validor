// Command validor runs validor's apply/destroy tests against a module's
// examples without a Go test module in the module repository.
//
// Run it from the module root:
//
//	go run github.com/cloudnationhq/az-cn-go-validor/cmd/validor@latest -example default
//
// It accepts validor's flags (-example, -exception, -local, -namespace,
// -skip-destroy, -examples-path) plus -mode, and the usual -test.* flags.
// These tests deploy real resources into the subscription you are signed in to.
package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"testing"

	validor "github.com/cloudnationhq/az-cn-go-validor"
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

var tests = []testing.InternalTest{
	{Name: "TestApplyNoError", F: func(t *testing.T) { validor.TestApplyNoError(t) }},
	{Name: "TestApplyAllParallel", F: func(t *testing.T) { validor.TestApplyAllParallel(t) }},
	{Name: "TestApplyAllSequential", F: func(t *testing.T) { validor.TestApplyAllSequential(t) }},
	{Name: "TestApplyAllLocal", F: func(t *testing.T) { validor.TestApplyAllLocal(t) }},
}

// testPattern returns the -test.run pattern for a mode.
func testPattern(mode string) (string, error) {
	name, ok := testsByMode[mode]
	if !ok {
		return "", fmt.Errorf("unknown mode %q: use single, parallel, sequential or local", mode)
	}
	return "^" + name + "$", nil
}

// applyDefaults sets the flags the user did not pass. Unlike go test, the
// command runs from the module root, so examples live in ./examples, and
// deployments need a longer timeout than go test's 10 minutes.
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

func matchString(pattern, name string) (bool, error) {
	return regexp.MatchString(pattern, name)
}

func main() {
	testing.Init()
	mode := flag.String("mode", "single", "Which examples to run: single (the ones in -example), parallel, sequential or local (all examples)")
	flag.Parse()

	if err := applyDefaults(flag.CommandLine, *mode); err != nil {
		fmt.Fprintln(os.Stderr, "validor:", err)
		os.Exit(2)
	}

	testing.Main(matchString, tests, nil, nil)
}
