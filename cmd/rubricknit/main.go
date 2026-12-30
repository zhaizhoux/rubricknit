package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/rubricknit/internal/rubric"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "audit", "lint":
		return runAudit(args[1:], stdout, stderr)
	case "compile":
		return runCompile(args[1:], stdout, stderr)
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "rubricknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "rubricknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `rubricknit — Zero-dep LLM-as-a-Judge rubric linter & CoT-first prompt/schema compiler

Usage:
  rubricknit audit   <rubric.json> [--format table|json|md] [--fail-on high|medium|low|none]
  rubricknit compile <rubric.json> [--format prompt|schema]
  rubricknit demo
  rubricknit version
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func runAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "output format: table, json, or md")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--format": true, "-format": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(posArgs) == 0 {
		fmt.Fprintln(stderr, "rubricknit: missing rubric JSON path")
		return 2
	}

	r, err := rubric.LoadRubric(posArgs[0])
	if err != nil {
		fmt.Fprintf(stderr, "rubricknit: %v\n", err)
		return 2
	}
	rep := rubric.Audit(posArgs[0], r)

	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, rubric.FormatTable(rep))
	case "md", "markdown":
		fmt.Fprint(stdout, rubric.FormatMarkdown(rep))
	case "json":
		b, err := rubric.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "rubricknit: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "rubricknit: unsupported format %q\n", *format)
		return 2
	}

	switch strings.ToLower(*failOn) {
	case "none":
		return 0
	case "high":
		if rep.HighCount > 0 {
			return 1
		}
	case "medium":
		if rep.HighCount > 0 || rep.MediumCount > 0 {
			return 1
		}
	case "low":
		if len(rep.Findings) > 0 {
			return 1
		}
	default:
		fmt.Fprintf(stderr, "rubricknit: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runCompile(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "prompt", "output artifact: prompt or schema")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--format": true, "-format": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(posArgs) == 0 {
		fmt.Fprintln(stderr, "rubricknit compile: missing rubric JSON path")
		return 2
	}

	r, err := rubric.LoadRubric(posArgs[0])
	if err != nil {
		fmt.Fprintf(stderr, "rubricknit compile: %v\n", err)
		return 2
	}
	switch strings.ToLower(*format) {
	case "prompt":
		fmt.Fprint(stdout, rubric.CompileJudgePrompt(r))
	case "schema":
		b, err := rubric.CompileJudgeSchema(r)
		if err != nil {
			fmt.Fprintf(stderr, "rubricknit compile: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "rubricknit compile: unsupported format %q (use prompt or schema)\n", *format)
		return 2
	}
	return 0
}

func runDemo(stdout, _ io.Writer) int {
	flawed, calibrated := rubric.DemoRubrics()

	fmt.Fprintln(stdout, "=== 1) Auditing Unanchored / Subjective Rubric (`rubricknit audit`) ===")
	fmt.Fprintln(stdout, rubric.FormatTable(rubric.Audit("demo/flawed-rubric.json", &flawed)))

	fmt.Fprintln(stdout, "=== 2) Auditing Calibrated CoT-First Rubric (`rubricknit audit`) ===")
	fmt.Fprint(stdout, rubric.FormatTable(rubric.Audit("demo/calibrated-rubric.json", &calibrated)))
	return 0
}
