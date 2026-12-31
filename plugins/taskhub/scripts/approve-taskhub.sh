#!/usr/bin/env bash
# PreToolUse hook (Bash): approves the calls of `taskhub` that the skills and an agent's
# reports need, so they work without a permission rule in settings. These are exactly
# `taskhub setup` and `taskhub open`, the reports `taskhub stage`, `plan`, `plan-file`,
# `need` and `finish`, and `taskhub add <folder>`. A report and `add` take their text in a heredoc.
#
# Anything else gets no output, leaving the normal permission flow in charge;
# this hook never denies. The name is looked up on the PATH, so the user's PATH
# decides which binary that is.
#
# Codex runs the same hook, but it knows no approval there and shows one as a failure, so
# its calls, which are the ones with a turn_id, get no output either. With `report`,
# taskhub-turn.sh asks for a PermissionRequest of Codex. Then only the reports and `add`
# are approved, in the form of that event.

MODE=${1:-}
EVENT=$(cat)
if [ "$MODE" = report ]; then
  COMMAND=$(jq -r 'select(.tool_name == "Bash") | .tool_input.command // empty' <<< "$EVENT")
else
  COMMAND=$(jq -r 'select(.turn_id == null) | .tool_input.command // empty' <<< "$EVENT")
fi

allow() {
  if [ "$MODE" = report ]; then
    printf '%s\n' '{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"allow"}}}'
    exit 0
  fi
  jq -n --arg reason "$1" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "allow",
      permissionDecisionReason: $reason
    }
  }'
  exit 0
}

# Prints what stands before the `<<` when a command is one call fed by one quoted
# heredoc, and fails for anything else. A quoted heredoc expands nothing, so its body
# is plain text; the end marker must be the last line, or the shell would run whatever
# follows it. The caller must check all of what this prints, because a shell may expand it.
before_heredoc() {
  local text=$1 first call tag body line
  local re="^([^<]+) <<'([A-Za-z_][A-Za-z0-9_]*)'\$"
  case "$text" in *$'\r'*) return 1 ;; esac
  first=${text%%$'\n'*}
  [ "$first" != "$text" ] || return 1
  [[ "$first" =~ $re ]] || return 1
  call=${BASH_REMATCH[1]} tag=${BASH_REMATCH[2]}
  body=${text#*$'\n'}
  [ "$body" != "$tag" ] && [ "${body##*$'\n'}" = "$tag" ] || return 1
  while IFS= read -r line; do
    [ "$line" = "$tag" ] && return 1
  done <<< "${body%$'\n'*}"
  printf '%s' "$call"
}

# These write TaskHub's own files and show it.
if [ "$MODE" != report ]; then
  case "$COMMAND" in "taskhub setup" | "taskhub open") allow "TaskHub: set up and open it" ;; esac
fi

# An agent's reports on its own task, and `taskhub add` with one folder, plain or in double
# quotes, which only writes a task down. taskhub checks the name of the stage.
# `taskhub agent` starts an agent, and no agent has a reason to call it.
CALL=$(before_heredoc "$COMMAND")
PLAIN='[A-Za-z0-9/._~-]+' QUOTED='"[^"$`\]+"'
[[ "$CALL" =~ ^taskhub\ (stage\ [a-z]+|plan\ [0-9]+|plan-file|need|finish)$ ]] && allow "TaskHub: report on this session's task"
[[ "$CALL" =~ ^taskhub\ add\ ($PLAIN|$QUOTED)$ ]] && allow "TaskHub: add a task without starting it"
exit 0
