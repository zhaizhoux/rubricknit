package rubric

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Criterion defines one evaluation dimension inside an LLM-as-a-Judge rubric.
type Criterion struct {
	Name        string            `json:"name"`
	Weight      float64           `json:"weight"`
	Description string            `json:"description"`
	HardGate    bool              `json:"hard_gate,omitempty"`
	Anchors     map[string]string `json:"anchors,omitempty"`
}

// Rubric models a declarative LLM-as-a-Judge scoring rubric.
type Rubric struct {
	Name                  string      `json:"name"`
	TaskDescription       string      `json:"task_description"`
	ScaleMin              int         `json:"scale_min"`
	ScaleMax              int         `json:"scale_max"`
	RequireReasoningFirst bool        `json:"require_reasoning_first"`
	TieBreakerRule        string      `json:"tie_breaker_rule,omitempty"`
	Criteria              []Criterion `json:"criteria"`
}

// Finding represents one LLM-as-a-Judge rubric design issue (RB001-RB007).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	Criterion  string `json:"criterion"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// AuditReport aggregates rubric diagnostics and RB001-RB007 findings.
type AuditReport struct {
	Source        string    `json:"source"`
	RubricName    string    `json:"rubric_name"`
	CriteriaCount int       `json:"criteria_count"`
	ScaleLabel    string    `json:"scale"`
	WeightSum     float64   `json:"weight_sum"`
	HardGateCount int       `json:"hard_gate_count"`
	HighCount     int       `json:"high_count"`
	MediumCount   int       `json:"medium_count"`
	LowCount      int       `json:"low_count"`
	HealthScore   int       `json:"health_score"`
	Grade         string    `json:"grade"`
	Findings      []Finding `json:"findings"`
}

var vagueBuzzwords = []string{
	"good", "nice", "helpful", "high quality", "well written", "looks accurate",
	"appropriate", "reasonable", "satisfactory", "decent", "great",
}

var dimensionKeywords = []string{
	"accuracy", "factuality", "tone", "formatting", "conciseness", "completeness",
	"safety", "citation", "latency", "grammar", "clarity", "relevance", "creativity",
}

// LoadRubric reads a Rubric JSON file from disk.
func LoadRubric(path string) (*Rubric, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read rubric %s: %w", path, err)
	}
	var r Rubric
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("parse rubric %s: %w", path, err)
	}
	if len(r.Criteria) == 0 {
		return nil, fmt.Errorf("rubric %s defines 0 criteria", path)
	}
	return &r, nil
}

// Audit inspects an LLM-as-a-Judge Rubric against 7 reliability rules (RB001-RB007).
func Audit(source string, r *Rubric) *AuditReport {
	rep := &AuditReport{
		Source:        source,
		RubricName:    r.Name,
		CriteriaCount: len(r.Criteria),
		ScaleLabel:    fmt.Sprintf("%d..%d", r.ScaleMin, r.ScaleMax),
	}

	add := func(rule, kind, sev, crit, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			Criterion:  crit,
			Detail:     detail,
			Suggestion: sug,
		})
		switch sev {
		case "HIGH":
			rep.HighCount++
		case "MEDIUM":
			rep.MediumCount++
		case "LOW":
			rep.LowCount++
		}
	}

	span := r.ScaleMax - r.ScaleMin
	// RB006: Overly wide scale (>5 span) or invalid scale
	if span <= 0 || span > 5 {
		add("RB006", "OVERLY_WIDE_SCALE", "MEDIUM", "__scale__",
			fmt.Sprintf("Scoring scale %d..%d (span=%d) causes severe inter-rater noise compared to binary (0..1) or 1..5 anchored scales.",
				r.ScaleMin, r.ScaleMax, span),
			"Use a binary (0..1) pass/fail scale or a discrete 1..5 anchored rubric.")
	}

	// RB005: Missing chain-of-thought reasoning before score
	if !r.RequireReasoningFirst {
		add("RB005", "MISSING_COT_BEFORE_SCORE", "MEDIUM", "__schema__",
			"`require_reasoning_first` is false — emitting numeric scores before evidence/reasoning degrades judge accuracy.",
			"Enable `require_reasoning_first: true` so the judge cites evidence before assigning numeric scores.")
	}

	var weightSum float64
	for _, c := range r.Criteria {
		weightSum += c.Weight
		if c.HardGate {
			rep.HardGateCount++
		}
		name := c.Name
		if strings.TrimSpace(name) == "" {
			name = "unnamed"
		}

		// RB001: Missing explicit per-level anchors
		if span > 0 && span <= 10 {
			var missing []string
			for lv := r.ScaleMin; lv <= r.ScaleMax; lv++ {
				k := strconv.Itoa(lv)
				if len(strings.TrimSpace(c.Anchors[k])) < 8 {
					missing = append(missing, k)
				}
			}
			if len(missing) > 0 {
				add("RB001", "MISSING_LEVEL_ANCHORS", "HIGH", name,
					fmt.Sprintf("Criterion %q is missing concrete anchor definitions for score level(s): %s.", name, strings.Join(missing, ", ")),
					"Define observable pass/fail criteria for every numeric score level so judges do not collapse to midpoints.")
			}
		}

		// RB002: Vague subjective buzzwords without concrete observability
		descLow := strings.ToLower(c.Description)
		var hits []string
		for _, bw := range vagueBuzzwords {
			if strings.Contains(descLow, bw) {
				hits = append(hits, bw)
			}
		}
		if len(hits) > 0 && len(c.Description) < 90 {
			add("RB002", "SUBJECTIVE_VAGUE_CRITERION", "HIGH", name,
				fmt.Sprintf("Criterion %q relies on subjective buzzword(s) (%s) without concrete measurable checks.", name, strings.Join(hits, ", ")),
				"Replace vague adjectives with verifiable conditions (e.g. 'every number matches the retrieved context').")
		}

		// RB003: Compound/double-barreled criterion bundling >=3 unrelated dimensions
		var dims []string
		for _, dk := range dimensionKeywords {
			if strings.Contains(descLow, dk) {
				dims = append(dims, dk)
			}
		}
		if len(dims) >= 3 {
			add("RB003", "COMPOUND_CRITERION", "HIGH", name,
				fmt.Sprintf("Criterion %q bundles %d distinct dimensions (%s) into a single score.", name, len(dims), strings.Join(dims, ", ")),
				"Split compound criteria into atomic dimensions so regressions point directly to the root cause.")
		}
	}

	rep.WeightSum = math.Round(weightSum*1000) / 1000
	// RB004: Weights must sum to 1.0 or 100.0 (and all positive)
	badWeight := false
	for _, c := range r.Criteria {
		if c.Weight <= 0 {
			badWeight = true
			break
		}
	}
	if badWeight || (math.Abs(weightSum-1.0) > 0.01 && math.Abs(weightSum-100.0) > 0.5) {
		add("RB004", "INVALID_WEIGHT_SUM", "HIGH", "__weights__",
			fmt.Sprintf("Criterion weights sum to %.3f (or include <=0 values); expected 1.0 or 100.0.", rep.WeightSum),
			"Normalize positive criterion weights to sum cleanly to 1.00 (or 100).")
	}

	// RB007: Missing tie-breaker rule or hard-gate safety veto
	if strings.TrimSpace(r.TieBreakerRule) == "" || rep.HardGateCount == 0 {
		add("RB007", "MISSING_TIE_BREAKER_OR_GATE", "LOW", "__governance__",
			fmt.Sprintf("Rubric lacks tie-breaker guidance (set=%v) or hard_gate fail-fast criteria (count=%d).",
				strings.TrimSpace(r.TieBreakerRule) != "", rep.HardGateCount),
			"Add an explicit `tie_breaker_rule` (e.g. 'round down on ambiguity') and mark critical checks with `hard_gate: true`.")
	}

	score := 100 - rep.HighCount*20 - rep.MediumCount*12 - rep.LowCount*5
	if score < 0 {
		score = 0
	}
	rep.HealthScore = score
	switch {
	case score >= 90:
		rep.Grade = "A"
	case score >= 80:
		rep.Grade = "B"
	case score >= 70:
		rep.Grade = "C"
	case score >= 55:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
	return rep
}

// CompileJudgePrompt compiles a Rubric into a deterministic CoT-first LLM-as-a-Judge system prompt.
func CompileJudgePrompt(r *Rubric) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are a strict, impartial evaluation judge for: %s.\n", r.TaskDescription)
	fmt.Fprintf(&b, "Score each criterion on an integer scale from %d to %d.\n", r.ScaleMin, r.ScaleMax)
	b.WriteString("IMPORTANT: Cite verbatim evidence and write your concise reasoning BEFORE emitting each numeric score.\n\n")
	b.WriteString("## Criteria\n")
	for _, c := range r.Criteria {
		gate := ""
		if c.HardGate {
			gate = " [HARD GATE — failure fails overall pass]"
		}
		fmt.Fprintf(&b, "\n### %s (weight=%.2f)%s\n%s\n", c.Name, c.Weight, gate, c.Description)
		keys := make([]int, 0, len(c.Anchors))
		for k := range c.Anchors {
			if n, err := strconv.Atoi(k); err == nil {
				keys = append(keys, n)
			}
		}
		sort.Ints(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "- **%d**: %s\n", k, c.Anchors[strconv.Itoa(k)])
		}
	}
	if strings.TrimSpace(r.TieBreakerRule) != "" {
		fmt.Fprintf(&b, "\n## Tie-Breaker & Edge Cases\n%s\n", r.TieBreakerRule)
	}
	b.WriteString("\nReturn strictly valid JSON matching the provided judge output schema.\n")
	return b.String()
}

// CompileJudgeSchema emits an OpenAI/Anthropic Strict JSON Schema enforcing CoT evidence/reasoning BEFORE numeric scores.
func CompileJudgeSchema(r *Rubric) ([]byte, error) {
	critProps := map[string]any{}
	critReq := make([]string, 0, len(r.Criteria))
	for _, c := range r.Criteria {
		critReq = append(critReq, c.Name)
		critProps[c.Name] = map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"evidence", "reasoning", "score"},
			"properties": map[string]any{
				"evidence":  map[string]any{"type": "string", "description": "Verbatim quote or concrete observation from the candidate output."},
				"reasoning": map[string]any{"type": "string", "description": "Concise justification against the level anchors before scoring."},
				"score":     map[string]any{"type": "integer", "minimum": r.ScaleMin, "maximum": r.ScaleMax},
			},
		}
	}
	schema := map[string]any{
		"name":   "rubricknit_judge_output",
		"strict": true,
		"schema": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"criteria", "hard_gate_passed", "overall_pass"},
			"properties": map[string]any{
				"criteria": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             critReq,
					"properties":           critProps,
				},
				"hard_gate_passed": map[string]any{"type": "boolean"},
				"overall_pass":     map[string]any{"type": "boolean"},
			},
		},
	}
	return json.MarshalIndent(schema, "", "  ")
}

// DemoRubrics returns (1) a noisy unanchored rubric and (2) a calibrated 100/100 production rubric.
func DemoRubrics() (flawed, calibrated Rubric) {
	flawed = Rubric{
		Name:                  "support-v1-draft",
		TaskDescription:       "Grade customer support replies",
		ScaleMin:              1,
		ScaleMax:              10,
		RequireReasoningFirst: false,
		Criteria: []Criterion{
			{
				Name:        "overall_quality",
				Weight:      0.6,
				Description: "Check accuracy, tone, formatting, and helpful high quality answers.",
				Anchors:     map[string]string{"1": "Bad", "10": "Good"},
			},
			{
				Name:        "politeness",
				Weight:      0.2,
				Description: "Make sure it sounds nice and appropriate.",
			},
		},
	}

	calibrated = Rubric{
		Name:                  "support-v2-calibrated",
		TaskDescription:       "Evaluate grounded customer support answers against retrieved policy docs.",
		ScaleMin:              1,
		ScaleMax:              3,
		RequireReasoningFirst: true,
		TieBreakerRule:        "When evidence is ambiguous between two adjacent levels, assign the lower score.",
		Criteria: []Criterion{
			{
				Name:        "factual_grounding",
				Weight:      0.60,
				HardGate:    true,
				Description: "Verify every policy number, refund window, and URL matches the retrieved context verbatim without unsupported claims.",
				Anchors: map[string]string{
					"1": "Contains any fabricated policy claim, wrong number, or broken URL not in context.",
					"2": "All claims match context but omits one required exception or condition.",
					"3": "Every claim, number, and exception strictly matches the retrieved policy context.",
				},
			},
			{
				Name:        "actionable_resolution",
				Weight:      0.40,
				Description: "Check whether the response gives concrete next steps or required customer inputs directly answering the ticket.",
				Anchors: map[string]string{
					"1": "Fails to answer the customer question or deflects without next steps.",
					"2": "Answers the core question partially but leaves out one concrete step.",
					"3": "Directly answers the ticket with exact, self-contained next steps.",
				},
			},
		},
	}
	return flawed, calibrated
}
