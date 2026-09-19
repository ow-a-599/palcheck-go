package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out io.Writer, errOut io.Writer) int {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(errOut)
	listen := fs.String("http", "", "serve HTTP checks on this address")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *listen != "" {
		if err := serve(*listen); err != nil {
			fmt.Fprintf(errOut, "palcheck: %v\n", err)
			return 1
		}
		return 0
	}
	candidates := fs.Args()
	if len(candidates) == 0 {
		fmt.Fprintln(errOut, "usage: palcheck [-http addr] text [text ...]")
		return 2
	}
	for _, candidate := range candidates {
		result := Check(candidate)
		fmt.Fprintf(out, "%s\t%t\n", result.Normalized, result.Palindrome)
	}
	return 0
}
