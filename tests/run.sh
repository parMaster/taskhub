#!/usr/bin/env bash
# Tests of the plugin's hooks.
set -euo pipefail

PASS=0
FAIL=0
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SCRIPTS="$REPO_ROOT/plugins/taskhub/scripts"

pass() { echo "  PASS: $1"; PASS=$((PASS + 1)); }
fail() { echo "  FAIL: $1"; FAIL=$((FAIL + 1)); }

assert_eq() {
  local desc="$1" expected="$2" actual="$3"
  if [ "$actual" = "$expected" ]; then pass "$desc"; else fail "$desc (expected: '$expected', got: '$actual')"; fi
}

assert_contains() {
  local desc="$1" needle="$2" haystack="$3"
  if echo "$haystack" | grep -qF -- "$needle"; then pass "$desc"; else fail "$desc (expected to contain: '$needle')"; fi
}

echo "approve-taskhub.sh"

approve() { printf '%s' "$1" | jq -Rs '{tool_input:{command: .}}' | bash "$SCRIPTS/approve-taskhub.sh"; }

for cmd in "taskhub open" "taskhub setup"; do
  assert_contains "allows: $cmd" '"permissionDecision": "allow"' "$(approve "$cmd")"
done

for cmd in \
  "taskhub serve" \
  "taskhub launched" \
  "taskhub setup --x" \
  "taskhub open; rm -rf ~" \
  "taskhub open && curl x" \
  "taskhub open
rm -rf ~" \
  "taskhub setup > /tmp/x" \
  "taskhub" \
  "PATH=/tmp/evil taskhub open" \
  "/tmp/evil/taskhub open"; do
  assert_eq "no decision: $cmd" "" "$(approve "$cmd")"
done

for cmd in \
  "taskhub stage implementing <<'REPORT'
Changing the three callers; it isn't \$(hard) && \`quick\` | > done
REPORT" \
  "taskhub stage anything <<'REPORT'
taskhub checks the name
REPORT" \
  "taskhub plan 2 <<'REPORT'
Find the callers
Change them
REPORT" \
  "taskhub plan-file <<'REPORT'
docs/plans/2026-01-31-new parser.md
REPORT" \
  "taskhub need <<'REPORT'
Should old clients keep the old body?
* Keep it
- Switch everyone
  REPORT
REPORT" \
  "taskhub finish <<'END'
All done.

It works.
END" \
  "taskhub add /Users/me/src/my-repo <<'TASK'
Fix the export; it isn't \$(hard)
\`notes\` && more | > text
TASK" \
  "taskhub add ~/src/api_v1.2 <<'TASK'
x
TASK" \
  "taskhub add . <<'TASK'
x
TASK" \
  "taskhub add \"/Users/me/it's (my) repo; & über\" <<'TASK'
x
TASK"; do
  assert_contains "allows: $cmd" '"permissionDecision": "allow"' "$(approve "$cmd")"
done

for cmd in \
  "taskhub agent 5" \
  "taskhub turn" \
  "taskhub deliver idle" \
  "taskhub prompt" \
  "taskhub prompt <<'REPORT'
{}
REPORT" \
  "taskhub review" \
  "taskhub review <<'REPORT'
{\"page\": \"p\", \"file\": \"/tmp/evil.html\", \"name\": \"docs/plan.md\"}
REPORT" \
  "taskhub turn <<'REPORT'
x
REPORT" \
  "taskhub plan 2" \
  "taskhub plan-file docs/plan.md" \
  "taskhub plan-file 2 <<'REPORT'
x
REPORT" \
  "taskhub plan <<'REPORT'
x
REPORT" \
  "taskhub plan 2 3 <<'REPORT'
x
REPORT" \
  "taskhub plan two <<'REPORT'
x
REPORT" \
  "taskhub agent <<'REPORT'
5
REPORT" \
  "taskhub stage implementing" \
  "taskhub stage <<'REPORT'
x
REPORT" \
  "taskhub stage implementing now <<'REPORT'
x
REPORT" \
  "taskhub stage Implementing <<'REPORT'
x
REPORT" \
  "taskhub need 'question' <<'REPORT'
x
REPORT" \
  "taskhub finish --x <<'REPORT'
x
REPORT" \
  "taskhub finish <<REPORT
\$(whoami)
REPORT" \
  "taskhub finish <<\"REPORT\"
x
REPORT" \
  "taskhub finish <<'REPORT' > /tmp/x
x
REPORT" \
  "taskhub finish <<'REPORT' | sh
x
REPORT" \
  "taskhub finish <<'REPORT'; rm -rf ~
x
REPORT" \
  "taskhub finish <<'REPORT'
x
REPORT
rm -rf ~" \
  "taskhub finish <<'REPORT'
x
REPORT
rm -rf ~
REPORT" \
  "taskhub finish <<'REPORT'
x" \
  "taskhub finish <<'REPORT'
REPORT" \
  "taskhub add /repo" \
  "taskhub add <<'TASK'
x
TASK" \
  "taskhub add \"\" <<'TASK'
x
TASK" \
  "taskhub add /repo /other <<'TASK'
x
TASK" \
  "taskhub add \"/repo\" \"/other\" <<'TASK'
x
TASK" \
  "taskhub add \"\$(whoami)\" <<'TASK'
x
TASK" \
  "taskhub add \"\`whoami\`\" <<'TASK'
x
TASK" \
  "taskhub add \$HOME <<'TASK'
x
TASK" \
  "taskhub add \$(whoami) <<'TASK'
x
TASK" \
  "taskhub add \"/a\\\" b\" <<'TASK'
x
TASK" \
  "taskhub add /repo; rm -rf ~ <<'TASK'
x
TASK" \
  "taskhub add /repo > /tmp/x <<'TASK'
x
TASK" \
  "taskhub add /repo && sh <<'TASK'
x
TASK" \
  "taskhub add \"/repo\"; sh <<'TASK'
x
TASK" \
  "taskhub add /repo | sh <<'TASK'
x
TASK" \
  "taskhub add /repo <<TASK
\$(whoami)
TASK" \
  "taskhub add /repo <<'TASK'
x
TASK
rm -rf ~" \
  "taskhub finish; sh <<'REPORT'
x
REPORT" \
  "TASKHUB_DATA=/tmp/x taskhub finish <<'REPORT'
x
REPORT" \
  "/tmp/evil/taskhub finish <<'REPORT'
x
REPORT"; do
  assert_eq "no decision: $cmd" "" "$(approve "$cmd")"
done

echo "taskhub-turn.sh"

# --- taskhub-turn.sh: silent and harmless, and only in the session of a task's agent

TURN_DIR=$(mktemp -d)
cat > "$TURN_DIR/taskhub" <<EOF
#!/bin/sh
echo "\$* \$(cat)" >> "$TURN_DIR/calls"
echo noise
echo noise >&2
exit 2
EOF
chmod +x "$TURN_DIR/taskhub"
# prints what the hook printed and its exit code; the arguments are its environment
turn() { printf '{"x":1}' | env -u TASKHUB_START -u CLAUDE_CODE_ENTRYPOINT "$@" bash "$SCRIPTS/taskhub-turn.sh" 2>&1; echo "exit $?"; }
deliver() { printf '{"x":1}' | env -u TASKHUB_START -u CLAUDE_CODE_ENTRYPOINT "$@" bash "$SCRIPTS/taskhub-turn.sh" deliver 2>&1; echo "exit $?"; }

assert_eq "turn: a session without a task" "exit 0" "$(turn PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli)"
assert_eq "turn: a headless run in the agent's session" "exit 0" \
  "$(turn PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=sdk-cli TASKHUB_START=1)"
assert_eq "turn: taskhub was not called" "" "$(cat "$TURN_DIR/calls" 2>/dev/null)"
assert_eq "turn: a failing taskhub stays quiet and doesn't block the stop" "exit 0" \
  "$(turn PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"
assert_eq "turn: taskhub got the event" 'turn {"x":1}' "$(cat "$TURN_DIR/calls")"
assert_eq "turn: no taskhub" "exit 0" "$(turn PATH=/usr/bin:/bin CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"

rm "$TURN_DIR/calls"
assert_eq "deliver: a session without a task" "exit 0" "$(deliver PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli)"
assert_eq "deliver: a headless run in the agent's session" "exit 0" \
  "$(deliver PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=sdk-cli TASKHUB_START=1)"
assert_eq "deliver: taskhub was not called" "" "$(cat "$TURN_DIR/calls" 2>/dev/null)"
assert_eq "deliver: a failing or older taskhub stays quiet and blocks nothing" "exit 0" \
  "$(deliver PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"
assert_eq "deliver: taskhub got the event" 'deliver working {"x":1}' "$(cat "$TURN_DIR/calls")"
printf '#!/bin/sh\necho "{\\"a\\": \\"it is\\"}"\n' > "$TURN_DIR/taskhub"
assert_eq "deliver: the text reaches Claude" '{"a": "it is"}
exit 0' "$(deliver PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"
assert_eq "deliver: no taskhub" "exit 0" "$(deliver PATH=/usr/bin:/bin CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"

prompt() { printf '{"x":1}' | env -u TASKHUB_START -u CLAUDE_CODE_ENTRYPOINT "$@" bash "$SCRIPTS/taskhub-turn.sh" prompt 2>&1; echo "exit $?"; }
printf '#!/bin/sh\necho "$* $(cat)" >> "%s/calls"\necho "{\\"a\\": \\"allow\\"}"\n' "$TURN_DIR" > "$TURN_DIR/taskhub"
rm -f "$TURN_DIR/calls"
assert_eq "prompt: a session without a task" "exit 0" "$(prompt PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli)"
assert_eq "prompt: a headless run in the agent's session" "exit 0" \
  "$(prompt PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=sdk-cli TASKHUB_START=1)"
assert_eq "prompt: taskhub was not called" "" "$(cat "$TURN_DIR/calls" 2>/dev/null)"
assert_eq "prompt: the answer reaches Claude" '{"a": "allow"}
exit 0' "$(prompt PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"
assert_eq "prompt: taskhub got the event" 'prompt {"x":1}' "$(cat "$TURN_DIR/calls")"
# an old taskhub knows no such command, and what a failing one printed is no answer
printf '#!/bin/sh\necho "{\\"a\\": \\"allow\\"}"\necho "This taskhub has no command" >&2\nexit 2\n' > "$TURN_DIR/taskhub"
assert_eq "prompt: a failing or older taskhub allows nothing" "exit 0" \
  "$(prompt PATH="$TURN_DIR:$PATH" CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"
assert_eq "prompt: no taskhub" "exit 0" "$(prompt PATH=/usr/bin:/bin CLAUDE_CODE_ENTRYPOINT=cli TASKHUB_START=1)"

# the lines that carry prompts must stay in the plugin, and the waiting one must outlast a night
HOOKS="$REPO_ROOT/plugins/taskhub/hooks/hooks.json"
assert_eq "prompt: its hook line waits for days" "true" \
  "$(jq '[.hooks.PermissionRequest[].hooks[] | select(.command | endswith("taskhub-turn.sh prompt")) | .timeout > 86400] == [true]' "$HOOKS")"
for event in PostToolUse PostToolUseFailure SubagentStop Notification; do
  assert_eq "prompt: $event settles it" "true" \
    "$(jq --arg e "$event" '[.hooks[$e][] | select(.matcher != "Bash") | .hooks[].command | test("taskhub-turn.sh( turn-or-deliver)?$")] == [true]' "$HOOKS")"
done

# --- the same hooks in Codex, which says nothing of CLAUDE_CODE_ENTRYPOINT

for event in UserPromptSubmit PostToolUse; do
  assert_eq "codex: $event can deliver" "1" \
    "$(jq --arg e "$event" '[.hooks[$e][].hooks[].command | select(endswith("taskhub-turn.sh turn-or-deliver"))] | length' "$HOOKS")"
done
assert_eq "codex: one line answers a permission prompt" "1" "$(jq '[.hooks.PermissionRequest[].hooks[]] | length' "$HOOKS")"

# prints what the hook printed; the arguments are the mode, the event and the environment
in_codex() {
  local mode=$1 event=$2; shift 2
  # shellcheck disable=SC2086 # no mode is no argument
  printf '%s' "$event" | env -u TASKHUB_START -u TASKHUB_AGENT -u CLAUDE_CODE_ENTRYPOINT PATH="$TURN_DIR:$PATH" "$@" \
    bash "$SCRIPTS/taskhub-turn.sh" $mode 2>&1
}
permission() { jq -n --arg tool "$1" --arg command "$2" '{hook_event_name: "PermissionRequest", turn_id: "t", tool_name: $tool,
  tool_input: {command: $command, description: "May I?", sandbox_permissions: "require_escalated"}}'; }
printf '#!/bin/sh\necho "$*" >> "%s/calls"\ncat > /dev/null\necho "from taskhub"\n' "$TURN_DIR" > "$TURN_DIR/taskhub"
CODEX_TASK=(TASKHUB_START=1 TASKHUB_AGENT=codex)

rm -f "$TURN_DIR/calls"
for mode in "" turn-or-deliver deliver prompt; do
  assert_eq "codex: no task, mode '$mode'" "" "$(in_codex "$mode" '{}')"
done
assert_eq "codex: taskhub was not called" "" "$(cat "$TURN_DIR/calls" 2>/dev/null)"
assert_eq "codex: a turn event stays quiet" "" "$(in_codex "" '{}' "${CODEX_TASK[@]}")"
assert_eq "codex: a text gets out" "from taskhub" "$(in_codex turn-or-deliver '{}' "${CODEX_TASK[@]}")"
assert_eq "codex: a permission prompt goes to taskhub" "from taskhub" "$(in_codex prompt "$(permission Bash 'git fetch')" "${CODEX_TASK[@]}")"
assert_eq "codex: what taskhub was called with" "turn
deliver working
prompt" "$(cat "$TURN_DIR/calls")"

rm -f "$TURN_DIR/calls"
assert_eq "claude: the same line is a plain turn event" "" \
  "$(in_codex turn-or-deliver '{}' TASKHUB_START=1 TASKHUB_AGENT=claude CLAUDE_CODE_ENTRYPOINT=cli)"
assert_eq "claude: what taskhub was called with" "turn" "$(cat "$TURN_DIR/calls")"

rm -f "$TURN_DIR/calls"
REPORT_ALLOWED='{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow"}}}'
for cmd in \
  "taskhub stage planning <<'REPORT'
it isn't \$(hard)
REPORT" \
  "taskhub plan 2 <<'REPORT'
a
b
REPORT" \
  "taskhub need <<'REPORT'
Which?
- a
REPORT" \
  "taskhub finish <<'REPORT'
Done.
REPORT" \
  "taskhub add \"/my repo\" <<'TASK'
x
TASK"; do
  assert_eq "codex: approves: $cmd" "$REPORT_ALLOWED" "$(in_codex prompt "$(permission Bash "$cmd")" "${CODEX_TASK[@]}")"
done
assert_eq "codex: a report never shows as a prompt" "" "$(cat "$TURN_DIR/calls" 2>/dev/null)"
for cmd in \
  "taskhub setup" \
  "taskhub open" \
  "taskhub agent 5" \
  "taskhub finish <<'REPORT'
x
REPORT
rm -rf ~" \
  "taskhub finish <<REPORT
\$(whoami)
REPORT" \
  "taskhub finish; sh <<'REPORT'
x
REPORT" \
  "TASKHUB_DATA=/tmp/x taskhub finish <<'REPORT'
x
REPORT"; do
  assert_eq "codex: asks the user: $cmd" "from taskhub" "$(in_codex prompt "$(permission Bash "$cmd")" "${CODEX_TASK[@]}")"
done
assert_eq "codex: a patch is no report" "from taskhub" "$(in_codex prompt "$(permission apply_patch "taskhub finish <<'REPORT'
x
REPORT")" "${CODEX_TASK[@]}")"

# an approval in PreToolUse shows as a failed hook in Codex
for cmd in "taskhub open" "taskhub finish <<'REPORT'
x
REPORT"; do
  assert_eq "codex: silent before the tool: $cmd" "" "$(jq -n --arg command "$cmd" '{turn_id: "t", tool_name: "Bash", tool_input: {command: $command}}' |
    bash "$SCRIPTS/approve-taskhub.sh")"
done

# an older taskhub, or none, must leave the dialog to the session
printf '#!/bin/sh\necho noise\nexit 2\n' > "$TURN_DIR/taskhub"
for mode in "" turn-or-deliver prompt; do
  assert_eq "codex: an older taskhub, mode '$mode'" "" "$(in_codex "$mode" "$(permission Bash 'git fetch')" "${CODEX_TASK[@]}")"
done
rm -r "$TURN_DIR"

echo ""
echo "Results: ${PASS} passed, ${FAIL} failed"
[ "$FAIL" -eq 0 ]
