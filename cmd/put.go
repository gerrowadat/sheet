package cmd

import (
	"bufio"
	"io"
	"log"

	"github.com/gerrowadat/sheet/lib"
	"github.com/spf13/cobra"
)

var (
	forcePut bool
	putCmd   = &cobra.Command{
		Use:   "put",
		Short: "Write data to gsheets",
		Long: `Write data from stdin to a range or worksheet.

e.g.:

# Write the contents of a file to a worksheet
> sheet put @myworkbook myworksheet < mydata.csv

# Write the contents of a file to a range
> sheet put @myworkbook 'myworksheet!A1:B2' < mydata.csv

This subcommand respects the --protect-worksheets flag and config item.

When writing to worksheet, the worksheet will be cleared first.
 - If you want to append data, use the append subcommand.

When writing to a range, the range size must match the size of the data being written. 
 - If the range is larger, the extra cells will be cleared. If the range is smaller, the write will fail.

 Note: 'sheet put' reads the entire input into memory before writing to the sheet, since we're writing to a fixed-size range.
  - If you are writing large amounts of data, consider using 'sheet append' instead.
`,
		Run: doPut,
	}
	teeCmd = &cobra.Command{
		Use:   "tee [data spec]",
		Args:  cobra.RangeArgs(1, 2),
		Short: "Write to a worksheet or range and copy stdin to stdout",
		Long: `Write data like 'sheet put' and pass the original input through to stdout.
The destination is cleared before writing. An empty input leaves it unchanged.
Worksheet protection and --force-put work as for 'sheet put'.`,
		Example: "  sheet tee @myworkbook myworksheet < data.csv | wc -l",
		Run:     doPut,
	}
)

func init() {
	for _, cmd := range []*cobra.Command{putCmd, teeCmd} {
		rootCmd.AddCommand(cmd)
		cmd.PersistentFlags().BoolVar(&forcePut, "force-put", false, "Override protect-worksheets and put data")
	}
}

func scanPutInput(cmd *cobra.Command, format sheet.DataFormat) ([][]string, error) {
	input := cmd.InOrStdin()
	if cmd.Name() == "tee" {
		input = io.TeeReader(input, cmd.OutOrStdout())
	}
	return sheet.ScanValues(bufio.NewReader(input), format)
}

func doPut(cmd *cobra.Command, args []string) {
	srv, err := sheet.GetService()

	if err != nil {
		log.Fatalf("Unable to retrieve Sheets client: %v", err)
	}

	spec, err := sheet.ExpandArgsToDataSpec(args)

	if err != nil {
		log.Fatalf("Unable to expand data spec: %v", err)
	}

	if spec.IsWorkbook() {
		log.Fatalf("Workbooks cannot be....putten to.")
	}
	if !spec.IsWorksheet() && !spec.Range.IsFixedSize() {
		log.Fatalf("Ranges must be of fixed size to be...putten to.")
	}

	// The write helpers clear the destination. Finish reading and copying first.
	data, err := scanPutInput(cmd, inputFormat)
	if err != nil {
		log.Fatalf("Unable to process input: %v", err)
	}
	if cmd.Name() == "tee" && len(data) == 0 {
		return
	}

	if spec.IsWorksheet() {
		err = sheet.WriteDataToWorksheet(srv, spec, data, protectWorksheets, forcePut)
		if err != nil {
			log.Fatalf("Unable to write data to worksheet: %v", err)
		}
	} else {
		err = sheet.WriteDataToRange(srv, spec, data)

		if err != nil {
			log.Fatalf("Unable to write data to range: %v", err)
		}
	}
}
