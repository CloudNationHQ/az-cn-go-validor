//go:build !validor_runner

package runner

import (
	"flag"
	"testing"
)

func TestTestPattern(t *testing.T) {
	tests := []struct {
		mode    string
		want    string
		wantErr bool
	}{
		{mode: "single", want: "^TestApplyNoError$"},
		{mode: "parallel", want: "^TestApplyAllParallel$"},
		{mode: "sequential", want: "^TestApplyAllSequential$"},
		{mode: "local", want: "^TestApplyAllLocal$"},
		{mode: "all", wantErr: true},
		{mode: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			got, err := testPattern(tt.mode)
			if (err != nil) != tt.wantErr {
				t.Fatalf("testPattern(%q) error = %v, wantErr %v", tt.mode, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("testPattern(%q) = %q, want %q", tt.mode, got, tt.want)
			}
		})
	}
}

func newFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("validor", flag.ContinueOnError)
	fs.String("examples-path", "", "")
	fs.String("test.timeout", "10m", "")
	fs.Bool("test.v", false, "")
	fs.String("test.run", "", "")
	return fs
}

func TestApplyDefaults(t *testing.T) {
	t.Run("fills unset flags", func(t *testing.T) {
		fs := newFlagSet()
		if err := fs.Parse(nil); err != nil {
			t.Fatal(err)
		}
		if err := applyDefaults(fs, "parallel"); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{
			"examples-path": "examples",
			"test.timeout":  "60m",
			"test.v":        "true",
			"test.run":      "^TestApplyAllParallel$",
		}
		for name, value := range want {
			if got := fs.Lookup(name).Value.String(); got != value {
				t.Errorf("-%s = %q, want %q", name, got, value)
			}
		}
	})

	t.Run("keeps flags the user passed", func(t *testing.T) {
		fs := newFlagSet()
		if err := fs.Parse([]string{"-examples-path=../examples", "-test.timeout=2h", "-test.run=^TestApplyAllLocal$"}); err != nil {
			t.Fatal(err)
		}
		if err := applyDefaults(fs, "single"); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{
			"examples-path": "../examples",
			"test.timeout":  "2h",
			"test.run":      "^TestApplyAllLocal$",
		}
		for name, value := range want {
			if got := fs.Lookup(name).Value.String(); got != value {
				t.Errorf("-%s = %q, want %q", name, got, value)
			}
		}
	})

	t.Run("rejects unknown mode", func(t *testing.T) {
		fs := newFlagSet()
		if err := fs.Parse(nil); err != nil {
			t.Fatal(err)
		}
		if err := applyDefaults(fs, "everything"); err == nil {
			t.Fatal("expected an error for an unknown mode")
		}
	})
}
