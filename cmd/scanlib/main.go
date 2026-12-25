package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/check"
	"git.furqansoftware.net/toph/scanlib/eval"
	"git.furqansoftware.net/toph/scanlib/gen"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "scanlib",
		Short: "Validate input files against Scanspec files, and generate code that reads them",
	}

	evalCmd := &cobra.Command{
		Use:     "eval <scanspec> [input]",
		Aliases: []string{"evaluate"},
		Short:   "Evaluate a Scanspec file against an input file, or standard input",
		Args:    cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := cmd.InOrStdin()
			if len(args) >= 2 {
				f, err := os.Open(args[1])
				if err != nil {
					return err
				}
				defer f.Close()
				input = f
			}
			return evalFile(args[0], input)
		},
		SilenceUsage: true,
	}
	rootCmd.AddCommand(evalCmd)

	checkCmd := &cobra.Command{
		Use:   "check <scanspec>...",
		Short: "Check Scanspec files for errors without evaluating them",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			failed, err := checkFiles(cmd.OutOrStdout(), args)
			if err != nil {
				return err
			}
			if failed > 0 {
				os.Exit(1)
			}
			return nil
		},
		SilenceUsage: true,
	}
	rootCmd.AddCommand(checkCmd)

	genCmd := &cobra.Command{
		Use:       "gen <language> <scanspec>",
		Aliases:   []string{"generate"},
		Short:     "Generate code that reads the input a Scanspec file describes",
		Long:      "Generate code that reads the input a Scanspec file describes, in one of the languages " + strings.Join(gen.Languages(), ", ") + ".",
		Args:      cobra.ExactArgs(2),
		ValidArgs: gen.Languages(),
		RunE: func(cmd *cobra.Command, args []string) error {
			return genFile(cmd.OutOrStdout(), args[0], args[1])
		},
		SilenceUsage: true,
	}
	rootCmd.AddCommand(genCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// evalFile evaluates the Scanspec file at path against input.
func evalFile(path string, input io.Reader) error {
	specsrc, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	source, err := ast.ParseString(path, string(specsrc))
	if err != nil {
		return err
	}

	_, err = eval.Evaluate(source, input)
	return err
}

// checkFiles parses and checks the Scanspec file at each of paths. It writes
// a line of the form "path: error" to w for each file that has an error, and
// returns the number of such files.
func checkFiles(w io.Writer, paths []string) (failed int, err error) {
	for _, path := range paths {
		specsrc, err := os.ReadFile(path)
		if err != nil {
			return failed, err
		}

		source, err := ast.ParseString(path, string(specsrc))
		if err == nil {
			err = check.Check(source)
		}
		if err != nil {
			failed++
			_, err = fmt.Fprintf(w, "%s: %s\n", path, err)
			if err != nil {
				return failed, err
			}
		}
	}
	return failed, nil
}

// genFile writes to w the code in language that reads the input the Scanspec
// file at path describes.
func genFile(w io.Writer, language, path string) error {
	specsrc, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	source, err := ast.ParseString(path, string(specsrc))
	if err != nil {
		return err
	}

	code, err := gen.Generate(language, source)
	if err != nil {
		return err
	}
	_, err = w.Write(code)
	return err
}
