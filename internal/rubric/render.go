package rubric

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatTable renders a crisp terminal LLM-as-a-Judge rubric audit summary.
func FormatTable(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "rubricknit — Zero-Dep LLM-as-a-Judge Rubric Linter & Prompt Compiler\n")
	fmt.Fprintf(&b, "=====================================================================\n")
	fmt.Fprintf(&b, "Rubric       : %s (%q | %d criteria | scale=%s | weight_sum=%.2f | hard_gates=%d)\n",
		r.Source, r.RubricName, r.CriteriaCount, r.ScaleLabel, r.WeightSum, r.HardGateCount)
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — rubric anchors, weights, atomicity, scale, and CoT-first schema are calibrated.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n---------------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-28s crit=%s\n", f.Severity, f.RuleID, f.Kind, f.Criterion)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a GitHub PR Markdown rubric audit summary.
func FormatMarkdown(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## rubricknit Judge-Rubric Report — `%s`\n\n", r.Source)
	fmt.Fprintf(&b, "**Health Score:** `%d/100 (Grade %s)` | **Scale:** `%s` | **Weight Sum:** `%.2f` | **Hard Gates:** `%d`\n\n",
		r.HealthScore, r.Grade, r.ScaleLabel, r.WeightSum, r.HardGateCount)
	if len(r.Findings) == 0 {
		b.WriteString("> **PASS** — Rubric is calibrated and ready for LLM-as-a-Judge sweeps.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Criterion | Detail |\n|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | **%s** | `%s` | %s |\n", f.RuleID, f.Severity, f.Criterion, f.Detail)
	}
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
