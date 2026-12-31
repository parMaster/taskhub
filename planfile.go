package main

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	kindPlanFile = "plan-file"
	// A plan that was built moves to this folder beside it.
	completedFolder = "completed"
	// The page gives up a little later than this.
	renderTimeout = 10 * time.Second

	errNoPlan = userError("The file of this plan is gone.")
)

// planFile is a plan that an agent wrote for its task.
type planFile struct {
	// Name is the path inside the task's folder
	Name string `json:"name"`
	// folder is the task's folder when the plan was reported, and file its full path then
	folder, file string
	// copyRow and copyPage are the page beside TaskHub, or empty
	copyRow, copyPage string
	ID                int64 `json:"id"`
	task              int64
}

// draft is the name under which a device keeps its unfinished notes.
func (p *planFile) draft() string { return fmt.Sprintf("plan:%d", p.ID) }

// page is the page of the plan for a device. Each has its own, because the notes in it belong to one page.
func (p *planFile) page(device int64) string {
	return filepath.Join(plansDir(), fmt.Sprintf("%d-%d.html", p.ID, device))
}

func plansDir() string { return filepath.Join(dataDir(), "plans") }

// checkPlan returns the real path of a plan and its name inside the folder. The path comes from an agent, so
// neither a link nor ".." may lead out of the folder, and only a markdown file is a plan.
func checkPlan(folder, file string) (path, name string, err error) {
	path, err = filepath.EvalSymlinks(file)
	if err != nil {
		return "", "", userError("There is no file " + fromHome(file) + ".")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".md") {
		return "", "", userError("A plan is a markdown file, and " + fromHome(file) + " is none.")
	}
	// the disk may ignore the case of a path, so the folders are compared and not their names
	for at := filepath.Dir(path); ; at = filepath.Dir(at) {
		if sameFolder(at, folder) {
			name, err = filepath.Rel(at, path)
			return path, name, err
		}
		if at == filepath.Dir(at) {
			return "", "", userError("The plan has to be inside the folder of the task, " + fromHome(folder) + ".")
		}
	}
}

// find returns where the plan is now, and its name there.
func (p *planFile) find() (path, name string, err error) {
	for _, file := range []string{p.file, filepath.Join(filepath.Dir(p.file), completedFolder, filepath.Base(p.file))} {
		if path, name, err = checkPlan(p.folder, file); err == nil {
			return path, name, nil
		}
	}
	return "", "", errNoPlan
}

// --- the store

// savePlan notes which plan the agent in that pane wrote, and returns the number of its task.
func (s *store) savePlan(ctx context.Context, session, pane string, by speaker, file string) (int64, error) {
	var own running
	err := s.write(ctx, func(tx *sql.Tx) error {
		var err error
		if own, err = inPane(ctx, tx, session, pane); err != nil {
			return err
		}
		if err := own.mayReport(by); err != nil {
			return err
		}
		var folder string
		err = tx.QueryRowContext(ctx, "SELECT coalesce((SELECT folder FROM projects WHERE name = project), '') FROM tasks WHERE id = ?",
			own.task).Scan(&folder)
		if err != nil {
			return err
		}
		path, _, err := checkPlan(folder, file)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO plans (task, folder, file, reported) VALUES (?, ?, ?, ?)
			ON CONFLICT (task, file) DO UPDATE SET folder = excluded.folder, reported = excluded.reported`, own.task, folder, path, now())
		return err
	})
	return own.task, err
}

// addPlans gives each task the plan that was reported last, as long as its file is there.
func addPlans(ctx context.Context, tx *sql.Tx, byID map[int64]*task) error {
	return each(ctx, tx, "SELECT id, task, folder, file FROM plans ORDER BY reported, id", func(rows *sql.Rows) error {
		p := &planFile{}
		if err := rows.Scan(&p.ID, &p.task, &p.folder, &p.file); err != nil {
			return err
		}
		t := byID[p.task]
		if t == nil {
			return nil
		}
		_, name, err := p.find()
		if err != nil {
			// an older plan that is still there stays on the task
			return nil //nolint:nilerr // a plan without a file is not shown
		}
		p.Name, t.PlanFile = visible(name), p
		return nil
	})
}

func (s *store) plans(ctx context.Context) ([]*planFile, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, task, folder, file, copy_row, copy_page FROM plans ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []*planFile
	for rows.Next() {
		p := &planFile{}
		if err := rows.Scan(&p.ID, &p.task, &p.folder, &p.file, &p.copyRow, &p.copyPage); err != nil {
			return nil, err
		}
		all = append(all, p)
	}
	return all, rows.Err()
}

func (s *store) plan(ctx context.Context, id int64) (*planFile, error) {
	all, err := s.plans(ctx)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(all, func(p *planFile) bool { return p.ID == id })
	if i < 0 {
		return nil, badRequestError("no such plan")
	}
	return all[i], nil
}

func (s *store) savePlanCopy(ctx context.Context, p *planFile, row, page string) error {
	p.copyRow, p.copyPage = row, page
	return s.write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE plans SET copy_row = ?, copy_page = ? WHERE id = ?", row, page, p.ID)
		return err
	})
}

// keepNote saves a note that TaskHub writes itself, and leaves the half-written note of the user alone.
func (s *store) keepNote(ctx context.Context, key string, taskID int64, text string) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO notes (key, task, text, created) VALUES (?, ?, ?, ?) ON CONFLICT (key) DO NOTHING",
			key, taskID, text, now())
		return err
	})
}

// asked returns the newest question of the newest session of a task, or 0.
func (s *store) asked(ctx context.Context, taskID int64) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(max(id), 0) FROM reports WHERE kind = 'need'
		AND start = (SELECT max(id) FROM starts WHERE task = ? AND session != '')`, taskID).Scan(&id)
	return id, err
}

// --- the command in the agent's session

// planFile saves the path of the plan that the agent wrote.
func (h *hub) planFile(ctx context.Context) error {
	text, why, err := readText(h.in)
	if err != nil {
		return err
	}
	if why == "" && strings.Contains(text, "\n") {
		why = "Give one path only."
	}
	if why != "" {
		return userError(why + " " + reportForm(kindPlanFile))
	}
	file, err := filepath.Abs(text)
	if err != nil {
		return err
	}
	session, pane, err := ownPane()
	if err != nil {
		return err
	}
	st, err := openOwnStore(ctx)
	if err != nil {
		return err
	}
	id, err := st.savePlan(ctx, session, pane, ownSpeaker(), file)
	if err := errors.Join(err, st.db.Close()); err != nil {
		return err
	}
	h.say(fmt.Sprintf("Task #%d has a Plan button now.", id))
	return nil
}

// --- the page of a plan

// webrev returns the path of webrev.py in the agterm plugin, as Claude Code has it installed, or else Codex.
func webrev() (string, error) {
	const script = "scripts/webrev.py"
	home := os.Getenv("HOME")
	var installed struct {
		Plugins map[string][]struct{ InstallPath string }
	}
	list := filepath.Join(cmp.Or(os.Getenv("CLAUDE_CONFIG_DIR"), filepath.Join(home, ".claude")), "plugins", "installed_plugins.json")
	// without that list there may still be the one of Codex
	if data, err := os.ReadFile(list); err == nil && json.Unmarshal(data, &installed) == nil { //nolint:gosec // the user's own settings
		for name, copies := range installed.Plugins {
			for _, c := range copies {
				if path := filepath.Join(c.InstallPath, script); strings.HasPrefix(name, "agterm@") && isFile(path) {
					return path, nil
				}
			}
		}
	}
	codexHome := cmp.Or(os.Getenv("CODEX_HOME"), filepath.Join(home, ".codex"))
	found, err := filepath.Glob(filepath.Join(codexHome, "plugins", "cache", "*", "agterm", "*", script))
	if err != nil || len(found) == 0 {
		return "", userError("Webrev was not found. Install the agterm plugin, which brings it along.")
	}
	return found[len(found)-1], nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// render writes the page of a plan for a device. It marks what changed since the plan was opened last.
func (p *planFile) render(ctx context.Context, device int64) error {
	path, _, err := p.find()
	if err != nil {
		return err
	}
	script, err := webrev()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(plansDir(), privateDir); err != nil {
		return err
	}
	line := "exec python3 " + shellWord(script) + " render " + shellWord(path) + " " + shellWord(p.page(device))
	seen := filepath.Join(plansDir(), fmt.Sprintf("%d.md", p.ID))
	if isFile(seen) {
		line += " --previous " + shellWord(seen)
	}
	ctx, cancel := context.WithTimeout(ctx, renderTimeout)
	defer cancel()
	var stderr strings.Builder
	cmd := loginShell(ctx, line)
	// the notes name the file as seen from here
	cmd.Dir, cmd.Stderr = p.folder, &stderr
	if err := cmd.Run(); err != nil {
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		return userError("Webrev could not show the plan: " + cmp.Or(lines[len(lines)-1], err.Error()))
	}
	source, err := os.ReadFile(path) //nolint:gosec // find checked it
	if err != nil {
		return err
	}
	return writeAtomic(seen, source)
}

// openPlan shows the plan in a row of its own beside TaskHub. A page that is still open keeps the notes in it.
func (s *server) openPlan(ctx context.Context, id int64) error {
	s.reviewing.Lock()
	defer s.reviewing.Unlock()
	p, err := s.store.plan(ctx, id)
	if err != nil {
		return err
	}
	if err := s.checkPlanCopy(ctx, p); err != nil {
		return err
	}
	everything, err := sessions(ctx)
	if err != nil {
		return err
	}
	if row := find(everything, p.copyRow); row != nil {
		return show(ctx, row)
	}
	if err := p.render(ctx, deviceOf(ctx)); err != nil {
		return err
	}
	return s.openBeside(ctx, everything, p.page(deviceOf(ctx)), fmt.Sprintf("Plan for #%d", p.task),
		func(row, page string) error { return s.store.savePlanCopy(ctx, p, row, page) })
}

// planPage returns a code with which a frame on a device can load the page of a plan once.
func (s *server) planPage(ctx context.Context, id int64) (string, error) {
	s.reviewing.Lock()
	defer s.reviewing.Unlock()
	p, err := s.store.plan(ctx, id)
	if err != nil {
		return "", err
	}
	saved, err := s.store.draft(ctx, p.draft())
	if err != nil {
		return "", err
	}
	device := deviceOf(ctx)
	// half-written notes belong to the page that they were written in, which may show an older plan
	if unfinished(saved) == "" || !isFile(p.page(device)) {
		if err := p.render(ctx, device); err != nil {
			return "", err
		}
	}
	return s.newFrame(frame{file: p.page(device), draft: p.draft(), device: device}), nil
}

// --- the notes on a plan

// lookForPlans follows the plans that are open beside TaskHub, and reports whether there are any.
func (s *server) lookForPlans(ctx context.Context) (bool, error) {
	all, err := s.store.plans(ctx)
	if err != nil {
		return false, err
	}
	var open bool
	var errs []error
	for _, p := range all {
		errs = append(errs, s.checkPlanCopy(ctx, p))
		open = open || p.copyPage != ""
	}
	return open, errors.Join(errs...)
}

// checkPlanCopy hands the notes on when the page beside TaskHub was submitted.
func (s *server) checkPlanCopy(ctx context.Context, p *planFile) error {
	if p.copyPage == "" {
		return nil
	}
	got, err := pageOutcome(ctx, p.copyPage)
	if err != nil {
		return err
	}
	switch got.State {
	case pageSubmitted:
		// the page is the key, so a server that stopped halfway sends nothing twice
		if err := s.sendNotes(ctx, p, p.copyPage, got.Value); err != nil {
			return err
		}
	case pageDismissed:
	case pageUnknown:
		// after a relaunch, agterm shows the same file as another page
		everything, err := sessions(ctx)
		if err != nil {
			return err
		}
		for _, row := range everything {
			if row.Content == contentPage && len(row.HTMLOverlays) > 0 && samePath(row.HTMLOverlays[0].File, p.page(0)) {
				return s.store.savePlanCopy(ctx, p, row.ID, row.HTMLOverlays[0].ID)
			}
		}
		return s.store.savePlanCopy(ctx, p, "", "")
	default:
		return nil
	}
	if err := closeCopies(ctx, p.copyRow, p.page(0)); err != nil {
		return err
	}
	return errors.Join(s.store.savePlanCopy(ctx, p, "", ""), showList(ctx, s.info))
}

// submitPlan takes the notes from a device. Without notes it only forgets the half-written ones.
func (s *server) submitPlan(ctx context.Context, id int64, value string) error {
	s.reviewing.Lock()
	defer s.reviewing.Unlock()
	p, err := s.store.plan(ctx, id)
	if err != nil {
		return err
	}
	page, err := os.ReadFile(p.page(deviceOf(ctx)))
	if err != nil {
		return errNoPlan
	}
	// each page is made once, so the same notes sent again after a lost answer are not a second text
	if err := s.sendNotes(ctx, p, hashed(string(page)+value), value); err != nil {
		return err
	}
	return s.store.saveDraft(ctx, p.draft(), new(string))
}

// sendNotes sends the notes on a plan to the session of its task, or keeps them on the task when that session is closed.
func (s *server) sendNotes(ctx context.Context, p *planFile, key, value string) error {
	if value = strings.TrimSpace(value); value == "" {
		return nil
	}
	name := filepath.Base(p.file)
	// a plan may be gone by the time that its notes come
	if _, found, err := p.find(); err == nil {
		name = found
	}
	key = "plan-" + key
	there, err := s.sessionIsThere(ctx, p.task)
	if err != nil {
		return err
	}
	if !there {
		return s.store.keepNote(ctx, key, p.task, "The session of this task is closed, so these notes on the plan "+name+
			" did not reach the agent. The next one gets them.\n\n"+value)
	}
	asked, err := s.store.asked(ctx, p.task)
	if err != nil {
		return err
	}
	parts := splitNotes("My notes on the plan "+name, value)
	for i, part := range parts {
		if err := s.writeTo(ctx, draftedMessage{key: fmt.Sprintf("%s-%d", key, i), text: part, task: p.task, question: asked}); err != nil {
			return err
		}
	}
	return nil
}

// sessionIsThere reports whether the newest session of a task is open and its agent runs.
func (s *server) sessionIsThere(ctx context.Context, taskID int64) (bool, error) {
	w, err := s.store.work(ctx, taskID)
	if err != nil || w.session == "" || w.process.isGone(ctx) {
		return false, err
	}
	everything, err := sessions(ctx)
	return find(everything, w.session) != nil, err
}

// splitNotes puts a head on the notes. Notes that are too long for one text become several, cut between two lines if possible.
func splitNotes(head, value string) []string {
	const numbers = 30
	room := maxMessage - length(head) - numbers
	var parts []string
	var part strings.Builder
	used := 0
	flush := func() {
		if used > 0 {
			parts = append(parts, strings.TrimSpace(part.String()))
			part.Reset()
			used = 0
		}
	}
	for line := range strings.Lines(value) {
		if used+length(line) > room {
			flush()
		}
		for _, r := range line {
			size := length(string(r))
			if used+size > room {
				flush()
			}
			_, _ = part.WriteRune(r)
			used += size
		}
	}
	flush()
	for i := range parts {
		title := head
		if len(parts) > 1 {
			title += fmt.Sprintf(", part %d of %d", i+1, len(parts))
		}
		parts[i] = title + ":\n\n" + parts[i]
	}
	return parts
}
