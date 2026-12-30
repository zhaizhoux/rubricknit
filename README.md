# rubricknit

> **Zero-dependency LLM-as-a-Judge eval rubric linter (`RB001`–`RB007`) & deterministic CoT-first judge prompt / OpenAI Strict JSON Schema compiler.**

Before burning hundreds of dollars on an LLM-as-a-Judge sweep, lint the rubric itself. Unanchored 1–10 scales, compound criteria (*"accuracy, tone, and formatting"*), subjective adjectives (*"helpful, high quality"*), weights summing to `0.80`, and emitting numeric scores before reasoning silently ruin judge consistency. `rubricknit` audits declarative rubric JSON files offline in milliseconds and compiles calibrated rubrics into ready-to-use **CoT-first judge system prompts** and **OpenAI Strict JSON Schemas (`evidence` → `reasoning` → `score`)**.

---

## Why `rubricknit`?

| Judge Eval Mistake | Finding Out After a 10,000-Row Sweep | `rubricknit` |
|---|---|---|
| 1–10 scale with missing per-level anchors | Judge collapses every output to 7/10 | **`RB001` / `RB006` enforce discrete anchored scales** |
| Subjective buzzwords (`helpful`, `nice`, `good`) | Unreproducible drift across model versions | **`RB002` flags unmeasurable adjectives** |
| Bundling accuracy + tone + formatting into one score | Impossible to tell why a prompt failed | **`RB003` detects compound criteria statically** |
| Asking for `score` before `evidence`/`reasoning` | ~15% lower judge agreement with humans | **`RB005` + `rubricknit compile --format schema` enforces CoT-first JSON** |

---

## Quick Start

### Install

```bash
go install github.com/zhaizhoux/rubricknit/cmd/rubricknit@latest
```

### Run Offline Demo

```bash
rubricknit demo
```

Real captured output:

```text
=== 1) Auditing Unanchored / Subjective Rubric (`rubricknit audit`) ===
rubricknit — Zero-Dep LLM-as-a-Judge Rubric Linter & Prompt Compiler
=====================================================================
Rubric       : demo/flawed-rubric.json ("support-v1-draft" | 2 criteria | scale=1..10 | weight_sum=0.80 | hard_gates=0)
Health Score : 0/100 (Grade F) | HIGH=6 MEDIUM=2 LOW=1

Findings
---------------------------------------------------------------------
  [MEDIUM] RB006 OVERLY_WIDE_SCALE            crit=__scale__
          Scoring scale 1..10 (span=9) causes severe inter-rater noise compared to binary (0..1) or 1..5 anchored scales.
          Fix: Use a binary (0..1) pass/fail scale or a discrete 1..5 anchored rubric.
  [MEDIUM] RB005 MISSING_COT_BEFORE_SCORE     crit=__schema__
          `require_reasoning_first` is false — emitting numeric scores before evidence/reasoning degrades judge accuracy.
          Fix: Enable `require_reasoning_first: true` so the judge cites evidence before assigning numeric scores.
  [HIGH  ] RB001 MISSING_LEVEL_ANCHORS        crit=overall_quality
          Criterion "overall_quality" is missing concrete anchor definitions for score level(s): 1, 2, 3, 4, 5, 6, 7, 8, 9, 10.
          Fix: Define observable pass/fail criteria for every numeric score level so judges do not collapse to midpoints.
  [HIGH  ] RB002 SUBJECTIVE_VAGUE_CRITERION   crit=overall_quality
          Criterion "overall_quality" relies on subjective buzzword(s) (helpful, high quality) without concrete measurable checks.
          Fix: Replace vague adjectives with verifiable conditions (e.g. 'every number matches the retrieved context').
  [HIGH  ] RB003 COMPOUND_CRITERION           crit=overall_quality
          Criterion "overall_quality" bundles 3 distinct dimensions (accuracy, tone, formatting) into a single score.
          Fix: Split compound criteria into atomic dimensions so regressions point directly to the root cause.
  [HIGH  ] RB001 MISSING_LEVEL_ANCHORS        crit=politeness
          Criterion "politeness" is missing concrete anchor definitions for score level(s): 1, 2, 3, 4, 5, 6, 7, 8, 9, 10.
          Fix: Define observable pass/fail criteria for every numeric score level so judges do not collapse to midpoints.
  [HIGH  ] RB002 SUBJECTIVE_VAGUE_CRITERION   crit=politeness
          Criterion "politeness" relies on subjective buzzword(s) (nice, appropriate) without concrete measurable checks.
          Fix: Replace vague adjectives with verifiable conditions (e.g. 'every number matches the retrieved context').
  [HIGH  ] RB004 INVALID_WEIGHT_SUM           crit=__weights__
          Criterion weights sum to 0.800 (or include <=0 values); expected 1.0 or 100.0.
          Fix: Normalize positive criterion weights to sum cleanly to 1.00 (or 100).
  [LOW   ] RB007 MISSING_TIE_BREAKER_OR_GATE  crit=__governance__
          Rubric lacks tie-breaker guidance (set=false) or hard_gate fail-fast criteria (count=0).
          Fix: Add an explicit `tie_breaker_rule` (e.g. 'round down on ambiguity') and mark critical checks with `hard_gate: true`.

=== 2) Auditing Calibrated CoT-First Rubric (`rubricknit audit`) ===
rubricknit — Zero-Dep LLM-as-a-Judge Rubric Linter & Prompt Compiler
=====================================================================
Rubric       : demo/calibrated-rubric.json ("support-v2-calibrated" | 2 criteria | scale=1..3 | weight_sum=1.00 | hard_gates=1)
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — rubric anchors, weights, atomicity, scale, and CoT-first schema are calibrated.
```

---

## CLI Usage

```bash
# Audit an eval rubric JSON in CI
rubricknit audit examples/rubric.json --fail-on high

# Compile calibrated rubric into a CoT-first Judge System Prompt or OpenAI Strict JSON Schema
rubricknit compile examples/rubric.json --format prompt
rubricknit compile examples/rubric.json --format schema
```

### Audit Rules (`RB001`–`RB007`)

| Rule ID | Severity | Check |
|---|---|---|
| `RB001` | `HIGH` | Missing concrete observable anchor descriptions for one or more score levels |
| `RB002` | `HIGH` | Subjective buzzwords (`helpful`, `nice`, `high quality`, `good`) without measurable checks |
| `RB003` | `HIGH` | Compound criterion bundling `>=3` orthogonal dimensions into a single score |
| `RB004` | `HIGH` | Criterion weights <=0 or failing to sum to `1.0` / `100.0` |
| `RB005` | `MEDIUM` | Missing `require_reasoning_first: true` (CoT-before-score requirement) |
| `RB006` | `MEDIUM` | Overly wide scoring scale (`span > 5`, e.g. 1–10 or 0–100) |
| `RB007` | `LOW` | Missing `tie_breaker_rule` or fail-fast `hard_gate` veto criterion |

---

## License

MIT License — see [LICENSE](LICENSE).
