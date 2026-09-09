package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

type options struct {
	json bool
}

type report struct {
	Results []Result `json:"results"`
	Errors  []string `json:"errors,omitempty"`
}

func parseArgs(args []string, stderr io.Writer) (options, []string, error) {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opts options
	fs.BoolVar(&opts.json, "json", false, "emit a JSON report")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: palcheck [--json] <candidate> [candidate...]")
	}
	if err := fs.Parse(args); err != nil {
		return opts, nil, err
	}
	return opts, fs.Args(), nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, candidates, err := parseArgs(args, stderr)
	if err != nil {
		return 2
	}
	if len(candidates) == 0 {
		fmt.Fprintln(stderr, "palcheck: provide at least one candidate")
		return 2
	}
	rep := report{Results: make([]Result, 0, len(candidates))}
	for _, candidate := range candidates {
		result, err := Check(candidate)
		if err != nil {
			rep.Errors = append(rep.Errors, candidate+": "+err.Error())
			continue
		}
		rep.Results = append(rep.Results, result)
	}
	if opts.json {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "palcheck: encode report:", err)
			return 2
		}
	} else {
		for _, result := range rep.Results {
			verdict := "not palindrome"
			if result.Palindrome {
				verdict = "palindrome"
			}
			fmt.Fprintln(stdout, result.Input+": "+verdict+" (normalized "+result.Normalized+")")
		}
		for _, message := range rep.Errors {
			fmt.Fprintln(stderr, "palcheck: "+message)
		}
	}
	if len(rep.Errors) > 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
