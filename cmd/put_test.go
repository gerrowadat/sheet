package cmd

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/gerrowadat/sheet/lib"
	"github.com/spf13/cobra"
)

func TestTeeCommand(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"tee"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.PersistentFlags().Lookup("force-put") == nil {
		t.Fatal("tee must support the same worksheet protection override as put")
	}
}

func TestScanPutInput(t *testing.T) {
	for _, tt := range []struct {
		name   string
		format sheet.DataFormat
		input  string
		want   [][]string
	}{
		{"csv", sheet.CsvFormat, "a,b\n\n1,2", [][]string{{"a", "b"}, {"1", "2"}}},
		{"tsv", sheet.TsvFormat, "α\tβ\n", [][]string{{"α", "β"}}},
		{"empty", sheet.CsvFormat, "", [][]string{}},
	} {
		for _, name := range []string{"put", "tee"} {
			t.Run(name+"/"+tt.name, func(t *testing.T) {
				var out bytes.Buffer
				cmd := &cobra.Command{Use: name}
				cmd.SetIn(strings.NewReader(tt.input))
				cmd.SetOut(&out)
				rows, err := scanPutInput(cmd, tt.format)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(rows, tt.want) {
					t.Errorf("rows = %q, want %q", rows, tt.want)
				}
				want := ""
				if name == "tee" {
					want = tt.input
				}
				if out.String() != want {
					t.Errorf("stdout = %q, want %q", out.String(), want)
				}
			})
		}
	}
}

func TestTeeOutputFailure(t *testing.T) {
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	cmd := &cobra.Command{Use: "tee"}
	cmd.SetIn(strings.NewReader("a,b\n"))
	cmd.SetOut(w)
	if _, err := scanPutInput(cmd, sheet.CsvFormat); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("got %v, want closed pipe error", err)
	}
}
