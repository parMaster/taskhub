package main

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const planName = "docs/plans/new parser.md"

// planBox is a box whose agent wrote a plan and reported it. Its python3 writes down how webrev.py was called.
type planBox struct {
	*reviewBox
	file string
}

func newPlan(t *testing.T) *planBox {
	t.Helper()
	b := &planBox{reviewBox: &reviewBox{agentBox: newWriter(t)}}
	if code, _, err := b.run("open"); code != 0 {
		t.Fatal("TaskHub did not open:", err)
	}
	// python3 <script> render <file> <out>
	b.script(filepath.Join(b.dir, "bin", "python3"), `echo "$@" >> "$TASKHUB_TEST_DIR/render.log"
printf '<!doctype html>\n<html><head><title>x</title></head><body>%s' "$$ " > "$4"
cat "$3" >> "$4"
`)
	plugin := filepath.Join(b.dir, "agterm plugin")
	b.ok(os.MkdirAll(filepath.Join(plugin, "scripts"), privateDir))
	b.write(filepath.Join(plugin, "scripts", "webrev.py"), "")
	b.dirs(".claude/plugins")
	b.write(filepath.Join(b.dir, "home", ".claude", "plugins", "installed_plugins.json"),
		toJSON(t, object{"plugins": object{"other@x": []object{{"installPath": "/x"}}, "agterm@x": []object{{"installPath": plugin}}}}))
	b.unset("CLAUDE_CONFIG_DIR")
	b.unset("CODEX_HOME")
	b.file = filepath.Join(b.folder, planName)
	b.ok(os.MkdirAll(filepath.Dir(b.file), privateDir))
	b.write(b.file, "# The plan\n")
	t.Chdir(b.folder)
	b.mustReport(planName+"\n", kindPlanFile)
	return b
}

func (b *planBox) openPlan() {
	b.Helper()
	b.post(b.info, "/api/plan", object{"plan": b.task().PlanFile.ID})
	if b.row() == "" {
		b.Fatal("the plan was not opened")
	}
}

// submit sends notes from the row beside TaskHub, and waits until TaskHub took them.
func (b *planBox) submit(notes string) {
	b.Helper()
	b.ctl("session", "overlay", "submit", "--value", notes, "--target", b.row())
	b.wait("the look of the server", func() bool {
		all, err := b.store(migrations()).plans(b.Context())
		b.ok(err)
		return all[0].copyPage == ""
	})
}

func (b *planBox) renders() []string {
	b.Helper()
	return strings.Split(strings.TrimSpace(b.read(filepath.Join(b.dir, "render.log"))), "\n")
}

func TestTheButtonIsThereAsLongAsThePlan(t *testing.T) {
	b := newPlan(t)
	equal(t, "the plan", b.task().PlanFile.Name, planName)
	equal(t, "the state", b.task().State, "left")
	b.mustReport("Built.", "finish")
	equal(t, "on a done task", b.task().PlanFile.Name, planName)

	completed := filepath.Join(filepath.Dir(b.file), completedFolder)
	b.ok(os.Mkdir(completed, privateDir))
	b.ok(os.Rename(b.file, filepath.Join(completed, filepath.Base(b.file))))
	equal(t, "after the move", b.task().PlanFile.Name, "docs/plans/completed/new parser.md")
	b.openPlan()
	b.submit("")
	b.openPlan()

	id := b.task().PlanFile.ID
	b.submit("")
	b.ok(os.RemoveAll(completed))
	equal(t, "without the file", b.task().PlanFile, nil)
	b.refuse("/api/plan", object{"plan": id}, "gone")
}

func TestOnlyAMarkdownFileInTheFolderIsAPlan(t *testing.T) {
	b := newPlan(t)
	b.sql("DELETE FROM plans")
	outside := filepath.Join(b.dir, "home", "secret.md")
	b.write(outside, "secret")
	b.write(filepath.Join(b.folder, "plan.txt"), "x")
	b.ok(os.Mkdir(filepath.Join(b.folder, "folder.md"), privateDir))
	b.ok(os.Symlink(outside, filepath.Join(b.folder, "link.md")))
	const inside = "inside the folder"
	for path, why := range map[string]string{outside: inside, "../secret.md": inside, "link.md": inside, "plan.txt": "markdown",
		"folder.md": "markdown", "missing.md": "no file", "a.md\nb.md": "one path", "": "missing"} {
		if code, _, err := b.report(path, kindPlanFile); code != 1 || !strings.Contains(err, why) {
			t.Errorf("%q: got %d %q, want %q", path, code, err, why)
		}
	}
	equal(t, "the button", b.task().PlanFile, nil)

	// a file that becomes a link later is no plan any more
	b.mustReport(b.file, kindPlanFile)
	id := b.task().PlanFile.ID
	b.ok(os.Remove(b.file))
	b.ok(os.Symlink(outside, b.file))
	equal(t, "after the swap", b.task().PlanFile, nil)
	b.refuse("/api/plan", object{"plan": id}, "gone")
}

func TestNotesOnAPlanReachTheAgent(t *testing.T) {
	b := newPlan(t)
	b.mustReport("The plan is written.\n- Go", "need")
	b.openPlan()
	first := b.row()
	b.openPlan()
	equal(t, "a second click shows the same row", []any{b.row(), len(b.renders())}, []any{first, 1})
	b.submit("## " + planName + ":1 ( )\n" + nasty)
	equal(t, "the row", b.row(), "")
	b.wait("the ring", func() bool { return strings.Contains(b.read(filepath.Join(b.dir, "calls.log")), "msg send") })

	// while it works, and it would be the same while it waits
	got := b.take(deliverWorking)
	for _, part := range []string{"about task #1", "My notes on the plan " + planName + ":", "touch owned"} {
		if !strings.Contains(got, part) {
			t.Errorf("%q is missing in %q", part, got)
		}
	}
	equal(t, "the task goes on", append(b.fates(), b.task().State), []string{messageDelivered, "left"})
	equal(t, "a second time", b.take(deliverIdle), "")

	b.write(b.file, "# The new plan\n")
	b.openPlan()
	renders := b.renders()
	equal(t, "what changed is marked", []bool{strings.Contains(renders[0], "--previous"), strings.Contains(renders[1], "--previous")},
		[]bool{false, true})
}

func TestAPlanWithoutNotesSendsNothing(t *testing.T) {
	b := newPlan(t)
	b.mustReport("Built.", "finish")
	b.openPlan()
	b.submit("\n")
	b.openPlan()
	b.ctl("session", "close", "--target", b.row())
	b.wait("the end of the plan", func() bool {
		all, err := b.store(migrations()).plans(t.Context())
		b.ok(err)
		return all[0].copyPage == ""
	})
	got := b.task()
	equal(t, "texts, notes and state", []any{len(got.Messages), len(got.Notes), got.State}, []any{0, 0, "done"})
}

func TestNotesStayOnTheTaskWithoutASession(t *testing.T) {
	b := newPlan(t)
	b.post(b.info, "/api/draft", object{"name": "note:1", "text": "half"})
	b.openPlan()
	b.ctl("session", "close", "--target", os.Getenv("AGTERM_SESSION_ID"))
	b.submit(nasty)
	got := b.task()
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0].Text, "is closed") || !strings.HasSuffix(got.Notes[0].Text, nasty) {
		t.Errorf("notes: %s", toJSON(t, got.Notes))
	}
	equal(t, "texts", len(got.Messages), 0)
	equal(t, "the half-written note", b.tasks(b.info).Drafts["note:1"], "half")
}

func TestAPlanThatAgtermBroughtBackStillTakesNotes(t *testing.T) {
	b := newPlan(t)
	b.openPlan()
	app := b.state()
	row := b.row()
	for _, s := range app.Windows[0].Sessions {
		if s["id"] == row {
			s["id"], s["htmlOverlays"] = "restored", []overlay{{ID: "new", File: filepath.Join(b.data, "plans", "1-0.html")}}
		}
	}
	app.Pages = map[string]outcome{"new": {State: pagePending}}
	b.app(&app)
	b.wait("the look of the server", func() bool {
		p, err := b.store(migrations()).plan(t.Context(), 1)
		b.ok(err)
		return p.copyPage == "new"
	})
	b.submit("late")
	equal(t, "texts", len(b.task().Messages), 1)
}

func TestAPlanOnADevice(t *testing.T) {
	b := newPlan(t)
	d := newTablet(b.sandbox)
	page := func() string {
		code := d.post(d.device, "/api/plan-page", object{"plan": 1}).Code
		status, text := d.request(d.device, http.MethodGet, framePath+code, "", nil)
		equal(t, "the frame", status, http.StatusOK)
		return text
	}
	first := page()
	if !strings.Contains(first, "# The plan") || !strings.Contains(first, "window.agterm") {
		t.Error("the page:", first)
	}
	d.post(d.device, "/api/draft", object{"name": "plan:1", "text": `{"webrev:1": "[[\"3\", \"half\"]]"}`})
	b.write(b.file, "# The new plan\n")
	if again := page(); !strings.Contains(again, "half") || !strings.Contains(again, "# The plan") {
		t.Error("half-written notes lost their page:", again)
	}

	b.calls("")
	for range 2 {
		d.post(d.device, "/api/submit-plan", object{"plan": 1, "text": "too long"})
	}
	b.wait("the ring", func() bool { return len(b.calls("msg send")) > 0 })
	equal(t, "texts and drafts", []int{len(b.task().Messages), len(d.tasks(d.device).Drafts)}, []int{1, 0})
	equal(t, "what agterm showed on the Mac", len(b.selects()), 0)
	if again := page(); !strings.Contains(again, "# The new plan") {
		t.Error("the plan is old:", again)
	}
	d.post(d.device, "/api/submit-plan", object{"plan": 1})
	equal(t, "texts without notes", len(b.task().Messages), 1)
}

func TestLongNotesBecomeSeveralTexts(t *testing.T) {
	equal(t, "short", splitNotes("Head", "a\n"), []string{"Head:\n\na"})
	line := strings.Repeat("ü😀", 1000) + "\n"
	// whole lines leave some room at the end of each text
	for value, want := range map[string]int{strings.Repeat(line, 7): 4, strings.Repeat(strings.TrimSpace(line), 7): 3} {
		parts := splitNotes("Head", value)
		var all []string
		for _, part := range parts {
			if length(part) > maxMessage {
				t.Error("a part is too long:", length(part))
			}
			_, text, _ := strings.Cut(part, ":\n\n")
			all = append(all, text)
		}
		equal(t, "parts", len(parts), want)
		clean := func(text string) string { return strings.ReplaceAll(text, "\n", "") }
		equal(t, "the whole text", clean(strings.Join(all, "")), clean(value))
	}
}

func TestThePromptNamesThePlanCommand(t *testing.T) {
	for _, name := range []string{claude, codex} {
		equal(t, name, strings.Contains(instructionsFor(name), "taskhub plan-file <<'REPORT'"), true)
	}
	equal(t, "Mac only", slices.Contains(onDevices(), "/api/plan"), false)
}
