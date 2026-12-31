# CLAUDE.md

This file provides guidance to Claude Code when working with this repository.

TaskHub is a task list in [agterm](https://github.com/umputun/agterm). One Go binary, `taskhub`, holds the store, the
server and the page. A small plugin connects Claude Code and Codex to it.

## Structure

- The root folder is the Go program, module `github.com/parMaster/taskhub`. `assets/tasks.html` is the page.
- `plugins/taskhub/` is the plugin: the skills `tasks` and `add-task`, and the hooks. `.claude-plugin/marketplace.json`
  makes this repository a marketplace.
- `tests/run.sh` tests the plugin's hooks.
- `docs/plans/` holds the plans, and `docs/plans/wbs-task-hub.md` the overall picture.

## Rules

- The program, this plugin and the agterm plugin of `parMaster/claude-dlc` update separately. So a command name of
  `taskhub` never goes away, and an older side must fail quietly.
- Three things are shared with that agterm plugin and must stay equal on both sides: the variable `TASKHUB_START`, the
  words `[task list ring]` in `message.go`, and the commands `taskhub deliver` and `taskhub review`.
- The hooks do nothing in a session that TaskHub didn't start.
- The tasks are in `claude-dlc/tasks` under the state folder. Users have their data there, so the path stays.
- Keep README.md up to date with each change that a user can see.
- This repository is public. Never commit `.envrc`, tasks, or personal paths.

## Versions

- The program's version is its git tag, like `v0.11.0`. The plugin's version is in `plugins/taskhub/.claude-plugin/plugin.json`;
  raise it on any change of the plugin's files, in the same commit.
- Each version gets a section in `CHANGELOG.md`: `## taskhub X.Y.Z - YYYY-MM-DD` or `## plugin X.Y.Z - YYYY-MM-DD`.

## Development

- Run `make test` before a commit: the Go tests, the linter and the hook tests.
- Try a change with `make try`, never with `make install`: the test build has its own store, so it can't upgrade or
  break the TaskHub in daily use.
