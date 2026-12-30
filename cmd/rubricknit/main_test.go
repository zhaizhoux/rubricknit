package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhaizhoux/rubricknit/internal/rubric"
)

func TestCLIDemoAuditAndCompile(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "rubricknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "rubricknit compile") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"RB001", "RB002", "RB003", "RB004", "RB005", "RB006", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}

	dir := t.TempDir()
	flawed, calibrated := rubric.DemoRubrics()
	bBad, _ := json.Marshal(flawed)
	bGood, _ := json.Marshal(calibrated)
	badP := filepath.Join(dir, "bad.json")
	goodP := filepath.Join(dir, "good.json")
	_ = os.WriteFile(badP, bBad, 0o644)
	_ = os.WriteFile(goodP, bGood, 0o644)

	out.Reset()
	if code := run([]string{"audit", badP, "--fail-on", "high"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on flawed rubric, got %d", code)
	}
	out.Reset()
	if code := run([]string{"lint", goodP, "--format", "json", "--fail-on", "low"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"health_score": 100`) {
		t.Fatalf("expected clean json pass, code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"audit", goodP, "--format", "md", "--fail-on", "none"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "**PASS**") {
		t.Fatalf("expected md pass, code=%d", code)
	}
	out.Reset()
	if code := run([]string{"compile", goodP, "--format", "prompt"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "HARD GATE") {
		t.Fatalf("compile prompt failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"compile", goodP, "--format", "schema"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"strict": true`) {
		t.Fatalf("compile schema failed: code=%d", code)
	}

	// Error codes
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"audit"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing audit path, got %d", code)
	}
	if code := run([]string{"compile"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing compile path, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown command, got %d", code)
	}
	if code := run([]string{"audit", goodP, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad format, got %d", code)
	}
	if code := run([]string{"compile", goodP, "--format", "yaml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad compile format, got %d", code)
	}
	if code := run([]string{"audit", goodP, "--fail-on", "bogus"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad fail-on, got %d", code)
	}
}
