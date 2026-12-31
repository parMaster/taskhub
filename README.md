# TaskHub

TaskHub is a list of everything you have to do, whether an agent works on it or not. It lives in [agterm](https://github.com/umputun/agterm), and starts Claude Code or Codex on a task when you want it to.

## Install

You need agterm 0.50+, `jq`, and Go to build the program; no C compiler. There are three parts:

| Part | What it does |
|---|---|
| `taskhub`, the program | the list, its store and its server |
| `taskhub`, the plugin | connects Claude and Codex to the list |
| [`agterm`](https://github.com/parMaster/claude-dlc#agterm), a plugin from `claude-dlc` | wakes a waiting Claude when you write to it, and shows reviews |

First the program:

```
go install github.com/parMaster/taskhub@latest
```

Then the plugins, in Claude Code:

```
/plugin marketplace add parmaster/claude-dlc
/plugin install agterm@parmaster-claude-dlc
/plugin marketplace add parMaster/taskhub
/plugin install taskhub@parmaster-taskhub
```

To run Codex on tasks, install both plugins in Codex too.

Update the program with the same `go install`, and the plugin at the same time, because its hook approves the commands that agents report with. In a checkout, `make install` installs what is there. If Claude Code refuses to update the plugin, see the next section.

### Known issue: Claude Code can't update the plugin

Seen with Claude Code 2.1.358. The plugin installs fine, but a later update stops with this message:

```
Failed to refresh marketplace 'parmaster-taskhub': Not updated: GitHub didn't say whether this is still the same repository. Try again later.
```

In `/plugin` it reads "1 marketplace could not be refreshed: parmaster-taskhub". Trying again later doesn't help. The likely cause is that this repository uses SHA-256 hashes: Claude Code refreshes a SHA-1 marketplace without trouble, and adding this one from scratch works too.

So add it again, each time you want a newer plugin:

1. Run these in Claude Code. The first one also uninstalls the plugin, and the last one brings it back in the newest version:

   ```
   /plugin marketplace remove parmaster-taskhub
   /plugin marketplace add parMaster/taskhub
   /plugin install taskhub@parmaster-taskhub
   ```

2. Run `/reload-plugins` in the sessions that are open, or restart them.

Your tasks, the shortcut and paired devices stay as they are, because the program keeps them and not the plugin. Codex isn't affected.

### From the agterm plugin 4.10.0 or older

The hooks for TaskHub were part of the agterm plugin until 4.10.0. Switch while no agent works on a task:

1. Update the agterm plugin to 5.0.0 or newer. With an older one next to the new plugin, TaskHub gets each event twice.
2. Install the `taskhub` plugin and the program, as above. Do both steps in Codex as well, if you use it.
3. Restart the sessions that were open.

Your tasks, the shortcut and paired devices stay as they are.

## The list

`/taskhub:tasks` sets it up. After that, Cmd-Shift-K opens TaskHub from any session or window, and goes back when pressed on TaskHub:

```
┌ New task, Enter to save. @project or @~/folder …      @web ┐
└────────────────────────────────────────────────────────────┘
6 open   2 needs me   1 waiting   2 done               TaskHub

support 1
 ○ #47  Answer the customer about the export    needs me    4m
web 2
 ○ #45  Button overlaps the footer on small …              50m
 ◌ #43  New logo files from design               waiting    5h
```

- **Add a task** by typing one line and pressing Enter. On a tablet, you can also tap **Add** at the right edge of the field. Click the blue label to choose a project, or type `@name` anywhere in the line. Without one, the task goes to the project shown at the right, which is the one of the newest task.
- **Or name a folder:** `@~/src/api Fix the export` puts the task into the project of that folder.
- **Finish it:** click the circle. Click it again under "done" to reopen the task.
- **Click a task** to set its state (left, needs me, waiting, done) and to add notes. Cmd-Enter saves a note. Addresses that start with `https://` become links.
- **Half-written text is kept,** also when the page or agterm closes.

## Agents

**Start** on a task runs Claude on it, in a background session in the project's folder. The session goes into the agterm workspace that is named after the project; a missing one is created. Claude gets the title and all notes, and runs with your own permission mode.

```
○ #46  Security alert: bump the yaml parser              [Open]   6m
       implementing  step 2 of 3  Changing the three callers of the …
○ #44  Rate limit returns 500 instead of 429   needs me  [Open]  12m
       The fix changes the error body too. Should old clients keep …
○ #43  Export drops the last column            needs me  [Open]   2m
       stopped without a report  I changed the handler. The tests …
```

- **The first start in a project asks for its folder,** just like “set” or “change” below. Choose from up to six recently used TaskHub folders or enter a path manually.
- **A folder leads to its project.** Open a task and press "change" or "set" to give it a folder. Only that task moves. The folder of a project is the root of its repo, so any folder inside the repo works too.
- **A folder without a project gets one,** named after the root of its repo. If another folder has that name already, the parent folder's name goes in front, like `work-api`. A name you chose with `@name` stays when its first start asks for the folder.
- **"general" holds the tasks without a project,** and never has a folder. Such a task moves to the project of the folder you give it.
- **The row shows what Claude last reported,** and how long ago. It turns orange when Claude asks something. The opened task shows the question with its answers.
- **Answer on the task.** A click on an offered answer sends it at once. Or write your own text under "Write to Claude" and press Cmd-Enter. That field is there whenever Claude can be reached, also while it works and when it is finished.
- **Claude gets the text within seconds when it waits for you,** and after its current tool calls when it works. It counts as your own words, but it approves nothing.
- **Permission prompts show on the task,** with the whole command or file content, and the row turns orange. Press "Allow once", "Always allow" or "Refuse", and write a reason or another instruction with "Refuse" if you like. "Always allow" names its rule and where it is saved. Characters that would be invisible are shown by their number, like `⟨U+202E⟩`.
- **The dialog in the session works too.** After a "yes" there, the card stays until the command has finished. "Refuse" lets Claude go on with something else, while "No" in the session stops the turn. A prompt of a background subagent shows only in TaskHub, until you press "Open the session" on it.
- **Some prompts are answered in the session only:** questions and plans in a dialog, network access from the sandbox, and an input of more than 200,000 characters. The task says that Claude waits there.
- **A review waits on the task too.** When Claude opens a page with [`webrev`](https://github.com/parMaster/claude-dlc/blob/main/plugins/agterm/skills/webrev/README.md), "Review" shows it in a row beside TaskHub. After Submit you are back in TaskHub. Closing the page only puts the review off, and "Cancel the review" ends it.
- **A task with a plan has a "Plan" button.** Open the task to see it. It appears when Claude has written a plan as a markdown file in the task's folder. It opens the plan in `webrev`, in a row beside TaskHub, also when the task is done or you have reviewed the plan before. The button stays when the plan moves to a `completed` folder beside it, and goes away when the file is deleted.
- **Your notes on a plan go to Claude,** and it goes on in the same task. Without notes, nothing is sent. When the session is closed, the task says so, and your notes become a note on it for the next agent. A plan that is still open in its row stays as it was; close it to see a newer version.
- **An answer to an old question never lands on a new one.** The text comes back with the reason when Claude has asked something new, went on without the answer, is gone, or its conversation was cleared. You can then send it again, keep it as a note, or drop it.
- **After Esc,** only a text you write later wakes Claude. An older one waits for the next turn.
- **Open shows the session.** You can answer there too. When the session is closed, the button turns back into Start.
- **When Claude is finished,** the task moves to "done" and keeps the result.
- **An opened task stays where it is,** also when it is finished or goes on after your answer. It moves to its new place once you close it, open another task or switch the tab.
- **Close a session you no longer need.** Open the done task and press "Close the session". Claude ends with it, and the task stays. Undo in agterm (Cmd-Z) brings the session back for a moment, unless agterm's settings turn undo off. A session with companions has to be closed in agterm, because they would close too.
- **The circle fills up like a pie** as Claude completes its steps. It stays empty during the first step, and when Claude reported no steps.
- **The opened task lists the steps,** if Claude reported some, and marks the ones that are done.
- **Silence turns the row orange too.** The row says why: Claude ended its turn without a report, hit an error or a usage limit, was interrupted with Esc, lost the task because its conversation was cleared, or is gone because its session closed. The opened task shows Claude's last message. Your next prompt in the session clears it, and so does the next report.
- **Work in the background is not silence.** While a command still runs after the turn, the row names that command.

### Codex

**Codex can work on a task too.** Open the task and press "Start Codex"; "Start" on the row is always Claude. Codex needs the plugins as well, in the same versions, and keeps its own copies of them. Two pickers beside the button choose the model and the thinking level. They begin at your Codex settings, and a choice counts for that one task. Without a list of models from Codex there are no pickers, and "Start Codex" still works.

```
[Start Claude]  [Start Codex]  [GPT-6.1 Terra (default) ⌄]  [medium (default) ⌄]
```

A Codex task reports, asks and takes your texts like one of Claude. These things differ:

- **A permission prompt shows in TaskHub only.** The session shows just that a hook runs. "Open the session" on the task gives the prompt back, and the dialog then appears there. Without a running TaskHub it appears there by itself.
- **There is no "Always allow",** because Codex takes no rule from a hook. Use the dialog in the session for that.
- **With automatic review in Codex,** TaskHub still asks you first. Codex doesn't tell a hook which requests it would review itself.
- **After Esc,** a text from TaskHub waits until your next prompt in the session.
- **A background command doesn't count as work after the turn,** because Codex doesn't go on when it ends.
- **"Codex has not begun"** means that no sign came within about 20 seconds. Codex may ask something in its session, or the plugin is missing there.

TaskHub starts Codex with these flags, for that one session only:

- `--dangerously-bypass-hook-trust`: an update of a plugin doesn't stop the task with a question about hooks. The price is that every enabled hook runs without your review and outside the sandbox. That includes hooks of other plugins and of the repo's own `.codex` folder, so start Codex only in folders that you trust.
- `--ask-for-approval on-request`: Codex asks when it needs more than its sandbox allows, whatever your settings say. Without it, Codex refuses that by itself in a folder it doesn't know, and no report gets through.
- `--no-daemon`: its reports land on its own task.

### How agents and TaskHub talk

Your texts stay in the store of TaskHub. The hooks of the plugins fetch them with `taskhub deliver`. Only a ring without the text wakes the agent, through the pane's [mailbox](https://github.com/parMaster/claude-dlc#mailbox-chat) for Claude and through `codex queue` for Codex:

```
page ──▶ store ◀── taskhub deliver ◀── hook, when the agent waits or after its tool calls
  └────▶ ring ──▶ pane mailbox or codex queue ──▶ wakes an agent that waits
```

The agent reports with these commands, which work only in a session that TaskHub started:

| Command | State of the task |
|---|---|
| `taskhub stage <name>`: analyzing, planning, implementing, reviewing, finalizing | left |
| `taskhub stage waiting`: something outside holds it up | waiting |
| `taskhub need`: a question. Lines at its end that start with `- ` are answers, and `* ` marks the recommended one | needs me |
| `taskhub plan <number>`: all steps, one per line, and the number of the one it is at | left |
| `taskhub plan-file`: the path of a plan that it wrote, a markdown file in the task's folder | stays |
| `taskhub finish`: the result. It is refused while steps after the current one are open | done |

The text goes in through a quoted heredoc:

```
taskhub need <<'REPORT'
Should old clients keep the old body?
* Keep it and add the new field
- Switch everyone to the new body
REPORT
```

A report approves nothing: a push or a merge still asks you as usual.

### Add a task from any session

Say "add this to TaskHub" or "put this on my list" in any Claude session, also one that TaskHub didn't start. The [`add-task`](plugins/taskhub/skills/add-task/SKILL.md) skill then runs this:

```
taskhub add "/Users/me/src/api" <<'TASK'
Rate limit returns 500 instead of 429
Seen while testing the export.
The handler drops the error type.
TASK
```

The first line is the title, and everything below it becomes a note. The folder leads to the project, as above, and `.` is the folder the session is in. The task is only added; you decide when to start it. The line you are typing on the page stays, and so does the project it goes to.

### The plugin's hooks

[`taskhub-turn`](plugins/taskhub/scripts/taskhub-turn.sh) hands the turns, tool calls and permission prompts of an agent to `taskhub`, and does nothing in a session that TaskHub didn't start. For a permission prompt it waits for your click in TaskHub, and it answers nothing by itself.

[`approve-taskhub`](plugins/taskhub/scripts/approve-taskhub.sh) approves these commands, so they work with no permission rule in settings. It stays silent for anything else:

- exactly `taskhub setup` and `taskhub open`
- the reports `stage`, `plan`, `plan-file`, `need` and `finish`, with their text in one quoted heredoc and nothing after it
- `taskhub add <folder>` in the same form, with one folder that holds no shell expansion

Your `PATH` decides which `taskhub` that is. In Codex, the approval comes when Codex asks for permission, and only for the reports and `add`.

## TaskHub on a tablet

A tablet can use TaskHub in its browser, over a VPN in which this Mac has a fixed address. It is off by default:

1. Connect the VPN on the Mac. A VPN that runs only on the router is not enough.
2. Press "Devices" at the top of TaskHub, then "Switch on". The address of TaskHub appears.
3. Press "Pair a device", open the address on the tablet, and type the code. It works once, for 5 minutes.

You can add and start tasks there, close the sessions of done tasks, answer questions and permission prompts, and review documents. What needs agterm on the screen stays on the Mac: opening a session, question dialogs, and prompts that are too long to show. Reviews and plans open over TaskHub there. The Mac has to be awake, with the VPN connected and the server of TaskHub running.

- **Whoever holds a paired device can start agents and approve commands.** "Remove" in the panel shuts a device out at once. A device that isn't paired gets an empty page.
- **The page is plain http inside the VPN.** Whoever runs the VPN server could read along.
- **Only addresses of a VPN tunnel are offered,** never one of the local network. While the VPN is down, TaskHub listens on 127.0.0.1 only.
- **The colors are those of agterm on the Mac.** TaskHub in agterm passes them on, so open it there once. Until then the tablet shows a neutral gray. The background stays the same while a review loads.
- **The address stays the same,** so a bookmark works. The key of the device is in its browser; if the browser deletes it, pair the device again.

## Server and data

The server looks every few seconds whether the agent's process is still there.

```
shortcut ─▶ taskhub open ──▶ starts the server if needed ─▶ shows the row
                                                             │
page in the row ◀── HTTP on 127.0.0.1, with a secret ──▶ server ─▶ tasks.db
```

The tasks live in `${XDG_STATE_HOME:-~/.local/state}/claude-dlc/tasks/tasks.db`, a SQLite file that only you can read. A small local server reads and writes it. The shortcut and agterm's launch start the server, so nothing is installed in macOS. After an update of `taskhub`, the next press replaces the running server. It listens on 127.0.0.1 only, unless you open TaskHub [on a tablet](#taskhub-on-a-tablet). Each start makes a new secret, and a request without it gets no data, so other web pages can't reach your tasks.

If the page says "Not connected, press the shortcut", the server is gone. One press starts it again and opens a new row. A row with text that could not be saved stays open next to it, so you can copy the text. After a reboot, agterm may show a connection error in the row for about a second, until the server runs again.

Setup adds two lines, and a rerun changes nothing that is already right:

- `hooks.conf`: `on app.launched … taskhub launched`. It reconnects TaskHub after agterm starts.
- `keymap.conf`: the `TaskHub` command with `cmd+shift+k`. If that shortcut is taken, the command is added without one. A shortcut you change or remove stays that way. A line from before 0.8.1 is called `Tasks`; setup renames it.

To remove TaskHub, delete both lines and close its row. The server runs until you log out or run `pkill -f "taskhub serve"`. Deleting the folder deletes your tasks. Uninstall the plugin with `/plugin`.

Both lines hold the full path of `taskhub`, because agterm has a `PATH` of its own. If you move the binary, run `/taskhub:tasks` again.

## Development

`make test` runs the Go tests, the linter and the tests of the hooks. To try a change, run `make try` from an agterm session. It builds the checkout and opens it as "TaskHub (test build)" next to your real one. The test build has a store, a server and a row of its own, in `${XDG_STATE_HOME:-~/.local/state}/claude-dlc/tasks-try/`. Sessions it starts report to that store, and load the `taskhub` plugin of the checkout. Delete that folder to start over. The variable `TASKHUB_DATA` is what names another store folder; `taskhub setup` refuses to run with it.

## License

MIT
