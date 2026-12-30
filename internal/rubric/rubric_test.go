package rubric

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditFlawedAndCalibratedRubrics(t *testing.T) {
	flawed, calibrated := DemoRubrics()

	// 1) Flawed rubric triggers RB001-RB007
	repBad := Audit("demo/flawed.json", &flawed)
	got := map[string]bool{}
	for _, f := range repBad.Findings {
		got[f.RuleID] = true
	}
	for _, want := range []string{"RB001", "RB002", "RB003", "RB004", "RB005", "RB006", "RB007"} {
		if !got[want] {
			t.Errorf("expected rule %s to trigger, findings=%+v", want, repBad.Findings)
		}
	}
	if repBad.Grade != "F" {
		t.Errorf("expected Grade F, got %s (%d)", repBad.Grade, repBad.HealthScore)
	}
	if !strings.Contains(FormatTable(repBad), "RB001") || !strings.Contains(FormatMarkdown(repBad), "`RB003`") {
		t.Errorf("missing expected output markers")
	}

	// 2) Calibrated rubric scores 100/100 Grade A and compiles to prompt + strict JSON schema
	repGood := Audit("demo/calibrated.json", &calibrated)
	if len(repGood.Findings) != 0 || repGood.HealthScore != 100 || repGood.Grade != "A" {
		t.Fatalf("expected 100/100 Grade A, got score=%d findings=%+v", repGood.HealthScore, repGood.Findings)
	}
	if !strings.Contains(FormatTable(repGood), "PASS") || !strings.Contains(FormatMarkdown(repGood), "**PASS**") {
		t.Errorf("expected PASS across renderers")
	}

	prompt := CompileJudgePrompt(&calibrated)
	if !strings.Contains(prompt, "HARD GATE") || !strings.Contains(prompt, "BEFORE emitting each numeric score") {
		t.Errorf("unexpected compiled prompt:\n%s", prompt)
	}
	schemaBytes, err := CompileJudgeSchema(&calibrated)
	if err != nil || !strings.Contains(string(schemaBytes), `"evidence"`) || !strings.Contains(string(schemaBytes), `"strict": true`) {
		t.Errorf("unexpected compiled schema: err=%v out=%s", err, string(schemaBytes))
	}
	if js, err := FormatJSON(repGood); err != nil || !strings.Contains(string(js), `"health_score": 100`) {
		t.Errorf("FormatJSON error: %v", err)
	}
}

func TestLoadRubricAndErrors(t *testing.T) {
	dir := t.TempDir()
	_, cal := DemoRubrics()
	b, _ := json.Marshal(cal)
	p := filepath.Join(dir, "rubric.json")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadRubric(p)
	if err != nil || loaded.Name != cal.Name {
		t.Fatalf("LoadRubric unexpected: %+v err=%v", loaded, err)
	}
	if _, err := LoadRubric("/nonexistent/rubric.json"); err == nil {
		t.Error("expected missing file error")
	}
	emptyP := filepath.Join(dir, "empty.json")
	_ = os.WriteFile(emptyP, []byte(`{"name":"empty","criteria":[]}`), 0o644)
	if _, err := LoadRubric(emptyP); err == nil {
		t.Error("expected 0 criteria error")
	}
}
