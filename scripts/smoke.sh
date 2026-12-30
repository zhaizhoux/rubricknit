#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/rubricknit" ./cmd/rubricknit

"$TMP_DIR/rubricknit" version | grep -q "rubricknit v"

"$TMP_DIR/rubricknit" demo > "$TMP_DIR/demo.txt"
grep -q "RB001" "$TMP_DIR/demo.txt"
grep -q "RB004" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"

"$TMP_DIR/rubricknit" audit examples/rubric.json --fail-on low | grep -q "100/100 (Grade A)"
"$TMP_DIR/rubricknit" compile examples/rubric.json --format schema | grep -q '"strict": true'

echo "smoke test passed"
