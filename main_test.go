package main

import (
	"context"
	"io"
	"slices"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestFlagsWorkBeforeAndAfterTheTreeID(t *testing.T) {
	for _, command := range []string{"download-tree", "download-sources"} {
		for _, tc := range []struct {
			name, output string
			args         []string
			verbose      bool
		}{
			{"before", "./out", []string{"--output", "./out", "--verbose", "42"}, true},
			{"after", "./out", []string{"42", "--output", "./out", "--verbose"}, true},
			{"either side", "./out", []string{"--verbose", "42", "--output", "./out"}, true},
			{"short names after", "./out", []string{"42", "-o", "./out", "-v"}, true},
			{"output only", "./out", []string{"42", "--output", "./out"}, false},
		} {
			t.Run(command+" "+tc.name, func(t *testing.T) {
				app := newApp()
				app.Writer, app.ErrWriter = io.Discard, io.Discard
				ran := false
				app.Command(command).Action = func(_ context.Context, c *cli.Command) error {
					ran = true
					if got := c.Args().Slice(); !slices.Equal(got, []string{"42"}) {
						t.Errorf("arguments = %q, want only the tree id", got)
					}
					if got := c.String("output"); got != tc.output {
						t.Errorf("output = %q, want %q", got, tc.output)
					}
					if got := c.Bool("verbose"); got != tc.verbose {
						t.Errorf("verbose = %v, want %v", got, tc.verbose)
					}
					return nil
				}
				if err := app.Run(context.Background(), append([]string{"ancestrydl", command}, tc.args...)); err != nil {
					t.Fatal(err)
				}
				if !ran {
					t.Fatal("the command did not run")
				}
			})
		}
	}
}
