# Changelog

Versions of the program `taskhub` and of its plugin, newest first.

## taskhub 0.13.0 - 2026-12-31

Update the plugin to 1.1.0 together with this. An older one makes the agent ask for permission to name its plan.

- When an agent has written a plan, the opened task shows "Plan". It opens the plan in Webrev, in a row beside TaskHub or
  over TaskHub on a tablet. The button stays when the task is done and when the plan moves to `completed/`.
- Your notes on the plan go to the session of the task. If that session is closed, they become a note on the task.

## plugin 1.1.0 - 2026-12-31

- The hook approves `taskhub plan-file`, with which an agent names the plan that it wrote.

## taskhub 0.12.1 - 2026-12-31

- An opened task no longer disappears when the agent finishes it or goes on with it. It stays open in its place, so you
  can read the result and write back. It moves once you close it, open another task or switch the tab.

## taskhub 0.12.0 - 2026-12-31

- The circle of a task fills up like a pie as the agent completes its steps.
- Click the blue label in the task field to choose a project from a list. Typing `@name` still works.
- When a task needs a folder, TaskHub suggests up to six recently used project folders instead of the folders of open
  sessions.

## taskhub 0.11.2 - 2026-12-31

- On a tablet, the Add button fills the height of the task field and gives visual feedback when tapped.

## taskhub 0.11.1 - 2026-12-31

- On a tablet, TaskHub keeps its background visible while a Webrev review loads so the screen no longer flashes white.

## taskhub 0.11.0 - 2026-12-31

- TaskHub has its own repository. Install it from `github.com/parMaster/taskhub@latest` from now on; the old address stays
  at 0.10.0. Your tasks, the shortcut and paired devices stay as they are.
- It needs the new `taskhub` plugin. Update the agterm plugin to 5.0.0 first, then install the `taskhub` plugin.

## plugin 1.0.0 - 2026-12-31

- The skills `tasks` and `add-task` and the hooks for TaskHub are a plugin of their own. They were part of the agterm
  plugin up to 4.10.0. `/agterm:tasks` is now `/taskhub:tasks`.

## taskhub 0.10.0 - 2026-12-31

Update the agterm plugin to 4.10.0 together with this, in Claude and in Codex. Without it, a Codex task shows no
reports, prompts or answers.

- "Start Codex" in an opened task runs Codex on it. It reports, asks, and takes your texts like Claude does. "Start" on
  the row stays Claude.
- Two pickers beside it choose the model and the thinking level for that one task. They begin at your Codex settings.
- Codex's permission prompts are answered in TaskHub with "Allow once" or "Refuse". "Open the session" gives the
  dialog back to the session.
- TaskHub starts Codex with `--dangerously-bypass-hook-trust`, so a plugin update doesn't stop a task with a question.
  Every enabled hook then runs there without a review. The README says what that means.
- A Codex that gives no sign for about 20 seconds after its start turns the row orange.
- A `claude` or `codex` that an agent runs by itself no longer changes the task, neither by its hooks nor by a report.

## taskhub 0.9.0 - 2026-12-31

- "Close the session" in the details of a done task closes its agterm session, also from a tablet. The task and its
  result stay. Undo in agterm brings the session back for a moment.
- A session with companions has to be closed in agterm, because they would close with it.

## taskhub 0.8.2 - 2026-12-31

- A tablet shows TaskHub and reviews in the colors that agterm uses on the Mac, instead of black and white. TaskHub in
  agterm passes them on, and TaskHub on the tablet follows a change of the theme. An open review keeps its colors.
- Until the colors are known, the page is a neutral gray, light or dark as the device is set.
- The text of an open task is larger, on the Mac as well.
- Hints, ages and labels have more contrast, on the Mac as well.

## taskhub 0.8.1 - 2026-12-31

- The product is called TaskHub everywhere: on the page, in its sidebar row, in messages and in the texts for agents.
  Texts that you send to an agent now begin with `[TaskHub]`. The `taskhub` commands keep their names.
- The command in agterm's keymap is called "TaskHub" instead of "Tasks". Run `/agterm:tasks` once to rename yours; its
  shortcut stays. Until then the old line keeps working.
- An open row gets the new name when TaskHub replaces it, which the first press of the shortcut after the update does.
  A row that holds unsaved text from before the update still stays open.

## taskhub 0.8.0 - 2026-12-31

Update the agterm plugin to 4.9.0 as well. Without it, reviews work on a tablet, but their buttons are small there.

- Open the list in a tablet's browser over a VPN. "Devices" at the top of the list switches this on. It is off by
  default, and the list then listens on an address of a connected VPN tunnel, besides 127.0.0.1.
- Each device is paired once with a code that works for 5 minutes. "Remove" shuts a device out at once.
- On the tablet you can add and start tasks, answer questions and permission prompts, and review documents. Sessions
  and question dialogs still open on the Mac only.
- A review opens in a sandboxed frame over the list. Its saved notes survive a reload, and become a note on the task
  if the review ends without them.
- Half-written text stays on the device where it was written.

## taskhub 0.7.0 - 2026-12-30

Update the agterm plugin to 4.8.0 together with this. Without it, prompts and reviews show in the session only. The
same goes for sessions that are open during the update.

- Answer permission prompts on the task: "Allow once", "Always allow" with the rule that Claude Code suggests, or
  "Refuse" with a reason. The card shows the whole input, and makes invisible characters visible.
- The dialog in the session still works, and the first answer counts. An answer goes to its own prompt only, and
  nothing but a click allows one.
- A waiting `webrev` review shows on its task and opens in a row beside the list.
- The row is orange while a prompt or a review waits, whatever the state of the task is.
- A prompt that only the session can answer shows as "asks something in its session".
- New commands `taskhub prompt` and `taskhub review`, for the plugin's hooks and its `webrev.py`.

## taskhub 0.6.0 - 2026-12-30

Update the agterm plugin to 4.7.0 together with this. Without it, you still answer in the session. The same goes for
sessions that are open during the update.

- Answer Claude on its task: click an offered answer, or write your own text. "Write to Claude" also works while
  Claude is busy and when it is finished.
- An answer to an old question never lands on a new one. It comes back with the reason, and you can send it again, keep
  it as a note, or drop it. The same happens after `/clear`, or when Claude is gone.
- `/clear` in a task's session turns the row orange, because Claude no longer knows the task.
- After Esc or an error, only a text that you write later wakes Claude.
- New command `taskhub deliver`, with which the plugin's hooks fetch your texts.

## taskhub 0.5.0 - 2026-12-30

Update the agterm plugin to 4.6.0 together with this. Without it, `taskhub add` asks for permission.

- New command `taskhub add <folder>`: any session can put a task on the list, with the title on the first line of a
  heredoc and notes below it. The task goes to the project of the folder. It is only added, never started.
- Such a task leaves your half-written line alone, and doesn't change the project that your next task goes to.
- The prompt of a started task no longer calls every note the user's own, because an agent may have written it.

## taskhub 0.4.0 - 2026-12-30

- A folder leads to its project. Give a task a folder, and it moves to the project of that repo; a missing project is
  created and named after the repo. The next session of the task opens in the workspace of that project.
- `@~/path` in the line of a new task does the same.
- "change" on a task moves only that task. Before, it changed the folder of the whole project.
- "general" holds the tasks without a project and no longer has a folder. If yours has one, the first start of the
  server moves the tasks that had a session to the project of that folder.
- When a new task is refused, the reason stays on the page for a few seconds.

## taskhub 0.3.0 - 2026-12-30

Update the agterm plugin to 4.5.0 together with this. Without it, `taskhub plan` asks for permission, and only a closed
session is noticed.

- New command for the agent: `taskhub plan <number>` reports the steps of a task. The row shows "step 2 of 3", and the
  opened task lists the steps. `taskhub finish` is refused while steps after the current one are open.
- A row turns orange when its agent ends a turn without a report, stops on an error, is interrupted, or is gone. It says
  why, and the opened task shows the agent's last message. The next prompt or report clears it.
- A command that still runs in the background after the turn doesn't count as silence. The row names it.
- A task whose agent is gone can be started again, even while agterm still holds the old session open.
- The store moves up to version 3 at the first start. An older `taskhub` can't open it after that. Agents that 0.2.0
  started can still report, but their silence is not noticed.

## taskhub 0.2.0 - 2026-12-30

Update the agterm plugin to 4.4.0 together with this. Without it, the commands that agents report with ask for
permission.

- A Start button on a task runs Claude on it, in a background session in the project's folder and workspace. The first
  start in a project asks for the folder. Open shows the session, and a closed session can be started again.
- New commands for the agent: `taskhub stage`, `taskhub need` and `taskhub finish`. The task's row shows the last
  report and its age, turns orange on a question, and the task keeps the result.
- `TASKHUB_DATA` names another store folder, with a server and a row of its own. `make try` runs a test build with it.
- The store moves up to version 2 at the first start. An older `taskhub` can't open it after that.

## taskhub 0.1.0 - 2026-12-30

- The task list is now one Go binary, in the `taskhub/` folder. It holds the store, the server and the page, and
  installs with `go install github.com/parMaster/claude-dlc/taskhub@latest`.
- It opens the store of the Python version and stops its server. `taskhub setup` replaces the Python lines in
  `hooks.conf` and `keymap.conf`, and keeps a shortcut you changed.
