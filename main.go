// Command resume-cli is an AI-powered resume parser and JD matcher.
//
// Subcommands:
//
//	parse    <pdf>            extract raw text from a resume PDF
//	extract  <pdf>            extract structured info via an AI model
//	score    <pdf> --jd <jd>  score a resume against a job description
package main

import (
	"os"

	"github.com/example/resume-cli/internal/cli"
)

func main() {
	// Pass only the arguments after the program name.
	code := cli.Run(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(code)
}
