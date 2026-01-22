package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	toForward bool
	toBack    bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   `path-converter [-f | -b] "<path>"`,
		Short: "Convert path separators between Windows (\\) and Unix (/).",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Require exactly one of -f or -b
			if toForward == toBack {
				return fmt.Errorf("choose exactly one of -f (to forward slashes) or -b (to backslashes)")
			}

			in := args[0]
			var out string
			if toForward {
				out = strings.ReplaceAll(in, "\\", "/")
			} else { // toBack
				out = strings.ReplaceAll(in, "/", "\\")
			}

			fmt.Println(out)
			return nil
		},
	}

	rootCmd.Flags().BoolVarP(&toForward, "forward", "f", false, "convert to forward slashes (/)")
	rootCmd.Flags().BoolVarP(&toBack, "back", "b", false, "convert to backslashes (\\)")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

