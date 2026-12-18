// Package engine ties content, checks, the cluster and the store together:
// starting labs and exams, running setup, grading and the selftest.
package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/riweston/kube-drills/engine/internal/check"
	"github.com/riweston/kube-drills/engine/internal/content"
	"github.com/riweston/kube-drills/engine/internal/kube"
	"github.com/riweston/kube-drills/engine/internal/store"
)

type Engine struct {
	ContentDir string // /opt/cka/content
	ConfigPath string // /opt/cka/config.env
	Kube       *kube.Client
	Store      *store.Store
	TermUser   string // whose home is cleared of scratch files before each setup

	mu       sync.Mutex // one setup or cleanup at a time
	busy     bool
	cancel   context.CancelFunc // cancels the setup in progress
	progress map[int64]*Progress
	pmu      sync.Mutex
}

type Progress struct {
	Lines []string `json:"lines"`
	Done  bool     `json:"done"`
	Err   string   `json:"error,omitempty"`
}

func New(contentDir, configPath string, k *kube.Client, s *store.Store) *Engine {
	return &Engine{ContentDir: contentDir, ConfigPath: configPath, Kube: k, Store: s, progress: map[int64]*Progress{}}
}

// Library re-reads content on every call so edits on the Mac show up live.
func (e *Engine) Library() (*content.Library, error) {
	return content.Load(e.ContentDir, e.ConfigPath)
}

func (e *Engine) helpers() string { return filepath.Join(e.ContentDir, "lib", "helpers.sh") }

func (e *Engine) checkEnv(lib *content.Library, t *content.Task, vars map[string]string) *check.Env {
	img := lib.Config["IMG_BUSYBOX"]
	if img == "" {
		img = "busybox:1.37"
	}
	return &check.Env{Kube: e.Kube, HelpersPath: e.helpers(), ScriptEnv: scriptEnv(t, vars), BusyboxImg: img}
}

func scriptEnv(t *content.Task, vars map[string]string) []string {
	env := []string{"TASK_ID=" + t.ID, "D=" + content.WorkDir(t.ID)}
	for k, v := range vars {
		env = append(env, "VAR_"+k+"="+v)
	}
	return env
}

// ------------------------------------------------------------------ progress

func (e *Engine) logf(id int64, format string, a ...any) {
	e.pmu.Lock()
	defer e.pmu.Unlock()
	p := e.progress[id]
	if p == nil {
		p = &Progress{}
		e.progress[id] = p
	}
	p.Lines = append(p.Lines, fmt.Sprintf(format, a...))
}

func (e *Engine) finish(id int64, err error) {
	e.pmu.Lock()
	defer e.pmu.Unlock()
	p := e.progress[id]
	if p == nil {
		p = &Progress{}
		e.progress[id] = p
	}
	p.Done = true
	if err != nil {
		p.Err = err.Error()
	}
}

func (e *Engine) Progress(id int64) *Progress {
	e.pmu.Lock()
	defer e.pmu.Unlock()
	if p, ok := e.progress[id]; ok {
		cp := *p
		cp.Lines = append([]string(nil), p.Lines...)
		return &cp
	}
	return nil
}

// ------------------------------------------------------------------ steps

func (e *Engine) runSteps(ctx context.Context, lib *content.Library, t *content.Task, vars map[string]string, steps []content.Step, log func(string)) error {
	data := lib.Data(t, vars)
	env := e.checkEnv(lib, t, vars)
	for i, s := range steps {
		var script string
		switch {
		case len(s.Namespaces) > 0:
			var names []string
			for _, n := range s.Namespaces {
				r, err := content.Render("namespace", n, data)
				if err != nil {
					return err
				}
				names = append(names, r)
			}
			script = "fresh_ns " + strings.Join(names, " ")
		case s.Apply != "":
			b, err := os.ReadFile(filepath.Join(t.Dir, s.Apply))
			if err != nil {
				return err
			}
			manifest, err := content.Render(s.Apply, string(b), data)
			if err != nil {
				return err
			}
			c := exec.CommandContext(ctx, "kubectl", "apply", "-f", "-")
			c.Env = append(os.Environ(), "KUBECONFIG=/etc/kubernetes/admin.conf")
			c.Stdin = strings.NewReader(manifest)
			if out, err := c.CombinedOutput(); err != nil {
				return fmt.Errorf("%s: apply %s: %s", t.ID, s.Apply, strings.TrimSpace(string(out)))
			}
			continue
		case s.Run != "":
			r, err := content.Render("run", s.Run, data)
			if err != nil {
				return err
			}
			script = r
		case s.Script != "":
			b, err := os.ReadFile(filepath.Join(t.Dir, s.Script))
			if err != nil {
				return err
			}
			r, err := content.Render(s.Script, string(b), data)
			if err != nil {
				return err
			}
			script = r
		}
		if out, err := env.Bash(ctx, "set -e\n"+script); err != nil {
			return fmt.Errorf("%s: step %d failed: %s", t.ID, i+1, tail(out, 6))
		}
		_ = log
	}
	return nil
}

func prepareWorkDir(id string) error {
	dir := content.WorkDir(id)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	return os.Chmod(dir, 0o777)
}

// ------------------------------------------------------------------ start

var ErrBusy = errors.New("busy setting up or cleaning up, try again in a moment")

func (e *Engine) StartLab(taskID string) (*store.Attempt, error) {
	lib, err := e.Library()
	if err != nil {
		return nil, err
	}
	t, ok := lib.Tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("unknown task %q", taskID)
	}
	a := &store.Attempt{Kind: "lab", Ref: t.ID, Title: t.Title, Status: "preparing"}
	qs := []store.Question{{Idx: 1, TaskID: t.ID, Domain: t.Domain, Weight: t.Weight, Vars: t.PickVars()}}
	return a, e.start(lib, a, qs)
}

// StartLesson starts a lesson: its steps are the questions, set up in order.
func (e *Engine) StartLesson(lessonID string) (*store.Attempt, error) {
	lib, err := e.Library()
	if err != nil {
		return nil, err
	}
	ls, ok := lib.Lessons[lessonID]
	if !ok {
		return nil, fmt.Errorf("unknown lesson %q", lessonID)
	}
	var qs []store.Question
	for i, id := range ls.Steps {
		t, ok := lib.Tasks[id]
		if !ok {
			return nil, fmt.Errorf("lesson %s: unknown task %q", lessonID, id)
		}
		qs = append(qs, store.Question{Idx: i + 1, TaskID: t.ID, Domain: t.Domain, Weight: t.Weight, Vars: t.PickVars()})
	}
	a := &store.Attempt{Kind: "lesson", Ref: ls.ID, Title: ls.Title, Status: "preparing"}
	return a, e.start(lib, a, qs)
}

func (e *Engine) StartExam(examID string) (*store.Attempt, error) {
	lib, err := e.Library()
	if err != nil {
		return nil, err
	}
	ex, ok := lib.Exams[examID]
	if !ok {
		return nil, fmt.Errorf("unknown exam %q", examID)
	}
	var qs []store.Question
	for i, q := range ex.Questions {
		t, ok := lib.Tasks[q.Task]
		if !ok {
			return nil, fmt.Errorf("exam %s: unknown task %q", examID, q.Task)
		}
		qs = append(qs, store.Question{Idx: i + 1, TaskID: t.ID, Domain: t.Domain, Weight: lib.ExamWeight(q), Vars: t.PickVars()})
	}
	a := &store.Attempt{Kind: "exam", Ref: ex.ID, Title: ex.Title, Status: "preparing", PassMark: ex.Pass,
		Duration: int64(ex.DurationOrDefault().Seconds())}
	return a, e.start(lib, a, qs)
}

func (e *Engine) start(lib *content.Library, a *store.Attempt, qs []store.Question) error {
	e.mu.Lock()
	if e.busy {
		e.mu.Unlock()
		return ErrBusy
	}
	e.busy = true
	e.mu.Unlock()

	prev, _ := e.Store.Current()
	if err := e.Store.CreateAttempt(a, qs); err != nil {
		e.release()
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.mu.Lock()
	e.cancel = cancel
	e.mu.Unlock()
	go func() {
		defer e.release()
		defer cancel()
		if prev != nil {
			e.logf(a.ID, "cleaning up %s", prev.Title)
			e.cleanupAttempt(ctx, lib, prev.ID)
		}
		e.logf(a.ID, "clearing the workspace")
		e.clearWorkspace(ctx, a.Kind)
		err := e.prepare(ctx, lib, a, qs)
		if ctx.Err() != nil { // ended while preparing: undo what was set up
			e.logf(a.ID, "cancelled, cleaning up")
			e.cleanupAttempt(context.Background(), lib, a.ID)
			e.finish(a.ID, ctx.Err())
			return
		}
		e.finish(a.ID, err)
		if err != nil {
			e.logf(a.ID, "setup failed: %v", err)
			_ = e.Store.SetStatus(a.ID, "failed")
			return
		}
		e.mu.Lock() // End holds mu while it cancels and marks the attempt ended
		if ctx.Err() == nil {
			_ = e.Store.SetStatus(a.ID, "active")
		}
		e.mu.Unlock()
		if ctx.Err() != nil {
			e.logf(a.ID, "cancelled, cleaning up")
			e.cleanupAttempt(context.Background(), lib, a.ID)
			return
		}
		e.logf(a.ID, "ready")
	}()
	return nil
}

func (e *Engine) release() { e.mu.Lock(); e.busy, e.cancel = false, nil; e.mu.Unlock() }

func (e *Engine) prepare(ctx context.Context, lib *content.Library, a *store.Attempt, qs []store.Question) error {
	type item struct {
		q store.Question
		t *content.Task
	}
	var isolated, exclusive, all []item
	for _, q := range qs {
		it := item{q, lib.Tasks[q.TaskID]}
		all = append(all, it)
		// a lesson's steps build on each other, so they set up one by one, in order
		if a.Kind == "lesson" || it.t.IsExclusive() {
			exclusive = append(exclusive, it)
		} else {
			isolated = append(isolated, it)
		}
	}
	// exclusive setups run one at a time, lowest setup_order first
	if a.Kind != "lesson" {
		sort.SliceStable(exclusive, func(i, j int) bool { return exclusive[i].t.SetupOrder < exclusive[j].t.SetupOrder })
	}
	total, n := len(all), 0
	var nmu sync.Mutex
	setup := func(it item) error {
		nmu.Lock()
		n++
		e.logf(a.ID, "[%d/%d] %s", n, total, it.t.Title)
		nmu.Unlock()
		if err := prepareWorkDir(it.t.ID); err != nil {
			return err
		}
		return e.runSteps(ctx, lib, it.t, it.q.Vars, it.t.Setup, nil)
	}
	// 1. questions that only touch their own Namespaces, in parallel
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	errs := make([]error, len(isolated))
	for i, it := range isolated {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, it item) {
			defer wg.Done()
			defer func() { <-sem }()
			errs[i] = setup(it)
		}(i, it)
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	// 2. questions that change shared state, in order
	for _, it := range exclusive {
		if err := setup(it); err != nil {
			return err
		}
	}
	// 3. late setup (e.g. break a node once everything else is scheduled)
	for _, it := range all {
		if len(it.t.LateSetup) == 0 {
			continue
		}
		if err := e.runSteps(ctx, lib, it.t, it.q.Vars, it.t.LateSetup, nil); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) cleanupAttempt(ctx context.Context, lib *content.Library, attemptID int64) {
	qs, err := e.Store.Questions(attemptID)
	if err != nil {
		return
	}
	// like setup: questions confined to their own Namespaces in parallel,
	// ones that touch shared state afterwards, one at a time
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	var exclusive []store.Question
	for _, q := range qs {
		t, ok := lib.Tasks[q.TaskID]
		if !ok {
			continue
		}
		if t.IsExclusive() {
			exclusive = append(exclusive, *q)
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(t *content.Task, vars map[string]string) {
			defer wg.Done()
			defer func() { <-sem }()
			e.teardown(ctx, lib, t, vars)
		}(t, q.Vars)
	}
	wg.Wait()
	for _, q := range exclusive {
		e.teardown(ctx, lib, lib.Tasks[q.TaskID], q.Vars)
	}
}

// Shutdown powers off every node; cka-cp goes last, a few seconds after this
// returns. The attempt in progress stays open, to resume after ./cka env start.
func (e *Engine) Shutdown(ctx context.Context) error {
	env := &check.Env{HelpersPath: e.helpers()}
	if out, err := env.Bash(ctx, "shutdown_cluster"); err != nil {
		return fmt.Errorf("shutdown: %v: %s", err, out)
	}
	return nil
}

// clearWorkspace runs before each setup so every attempt starts from the cluster
// as built: leftovers from earlier labs (cluster-wide objects, node labels,
// taints and cordons, extra static Pods, Helm repos) are removed, task storage
// on every node is wiped, and the terminal user's scratch files go too.
// Exams also leave kubectl on an empty context, as the real exam does.
func (e *Engine) clearWorkspace(ctx context.Context, kind string) {
	env := &check.Env{HelpersPath: e.helpers()}
	if out, err := env.Bash(ctx, "clear_workspace "+shellQuote(e.TermUser)+" "+shellQuote(kind)); err != nil {
		log.Printf("clear workspace: %v: %s", err, out)
	}
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// teardown runs a task's cleanup steps and deletes the namespaces its setup
// created, so finished labs don't pile up in the cluster.
func (e *Engine) teardown(ctx context.Context, lib *content.Library, t *content.Task, vars map[string]string) {
	_ = e.runSteps(ctx, lib, t, vars, t.Cleanup, nil)
	_ = os.RemoveAll(content.WorkDir(t.ID))
	data := lib.Data(t, vars)
	var names []string
	for _, s := range t.Setup {
		for _, n := range s.Namespaces {
			if r, err := content.Render("namespace", n, data); err == nil && r != "" {
				names = append(names, r)
			}
		}
	}
	if len(names) > 0 {
		args := append([]string{"delete", "ns", "--ignore-not-found", "--wait=false"}, names...)
		c := exec.CommandContext(ctx, "kubectl", args...)
		c.Env = append(os.Environ(), "KUBECONFIG=/etc/kubernetes/admin.conf")
		_ = c.Run()
	}
}

// Reset re-runs one question's setup.
func (e *Engine) Reset(attemptID int64, idx int) error {
	lib, err := e.Library()
	if err != nil {
		return err
	}
	q, t, err := e.question(lib, attemptID, idx)
	if err != nil {
		return err
	}
	e.mu.Lock()
	if e.busy {
		e.mu.Unlock()
		return ErrBusy
	}
	e.busy = true
	e.mu.Unlock()
	defer e.release()
	ctx := context.Background()
	_ = e.runSteps(ctx, lib, t, q.Vars, t.Cleanup, nil)
	if err := prepareWorkDir(t.ID); err != nil {
		return err
	}
	if err := e.runSteps(ctx, lib, t, q.Vars, t.Setup, nil); err != nil {
		return err
	}
	return e.runSteps(ctx, lib, t, q.Vars, t.LateSetup, nil)
}

// DoStep runs a lesson step's reference solution for you, so you can go on to
// the next step, then checks it. The step is marked as done for you: it doesn't
// count as solved in your stats.
func (e *Engine) DoStep(ctx context.Context, attemptID int64, idx int) (*store.Grade, error) {
	a, err := e.Store.Attempt(attemptID)
	if err != nil {
		return nil, err
	}
	if a.Kind != "lesson" || a.Status != "active" {
		return nil, errors.New("only a step of a running lesson can be done for you")
	}
	lib, err := e.Library()
	if err != nil {
		return nil, err
	}
	q, t, err := e.question(lib, attemptID, idx)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	if e.busy {
		e.mu.Unlock()
		return nil, ErrBusy
	}
	e.busy = true
	e.mu.Unlock()
	defer e.release()
	sol, err := content.Render("solution", t.Solution, lib.Data(t, q.Vars))
	if err != nil {
		return nil, err
	}
	if out, err := e.checkEnv(lib, t, q.Vars).Bash(ctx, "set -eo pipefail\n"+sol); err != nil {
		return nil, fmt.Errorf("the solution didn't run cleanly (an earlier step may be missing): %s", tail(out, 4))
	}
	if err := e.Store.SetAssisted(attemptID, idx); err != nil {
		return nil, err
	}
	results := e.RunChecks(ctx, lib, t, q.Vars, 45*time.Second)
	g := &store.Grade{At: time.Now(), Results: results, Total: len(results)}
	for _, r := range results {
		if r.Pass {
			g.Passed++
		}
	}
	return g, e.Store.SaveGrade(attemptID, idx, g)
}

// End finishes an attempt straight away and cleans up its questions in the
// background. Ending one that is still preparing cancels its setup; the setup
// goroutine then cleans up whatever it had created.
func (e *Engine) End(attemptID int64) error {
	a, err := e.Store.Attempt(attemptID)
	if err != nil {
		return err
	}
	if a.Status == "ended" {
		return nil
	}
	e.mu.Lock()
	if a.Status == "preparing" && e.cancel != nil {
		e.cancel()
		err := e.Store.SetStatus(attemptID, "ended")
		e.mu.Unlock()
		return err
	}
	if e.busy {
		e.mu.Unlock()
		return ErrBusy
	}
	e.busy = true
	e.mu.Unlock()
	if err := e.Store.SetStatus(attemptID, "ended"); err != nil {
		e.release()
		return err
	}
	go func() {
		defer e.release()
		if lib, err := e.Library(); err == nil {
			e.cleanupAttempt(context.Background(), lib, attemptID)
		}
	}()
	return nil
}

// ------------------------------------------------------------------ grading

func (e *Engine) question(lib *content.Library, attemptID int64, idx int) (*store.Question, *content.Task, error) {
	qs, err := e.Store.Questions(attemptID)
	if err != nil {
		return nil, nil, err
	}
	for _, q := range qs {
		if q.Idx == idx {
			t, ok := lib.Tasks[q.TaskID]
			if !ok {
				return nil, nil, fmt.Errorf("task %q no longer exists", q.TaskID)
			}
			return q, t, nil
		}
	}
	return nil, nil, fmt.Errorf("no question %d in attempt %d", idx, attemptID)
}

// RunChecks grades a task with given vars (no persistence).
func (e *Engine) RunChecks(ctx context.Context, lib *content.Library, t *content.Task, vars map[string]string, minTimeout time.Duration) []check.Result {
	data := lib.Data(t, vars)
	env := e.checkEnv(lib, t, vars)
	env.MinTimeout = minTimeout
	results := make([]check.Result, len(t.Checks))
	for i, spec := range t.Checks {
		r, err := spec.Render(data)
		if err != nil {
			results[i] = check.Result{Name: spec.Name, Type: spec.Type(), Detail: "template: " + err.Error()}
			continue
		}
		results[i] = check.Run(ctx, env, r)
	}
	return results
}

func (e *Engine) Check(ctx context.Context, attemptID int64, idx int) (*store.Grade, error) {
	lib, err := e.Library()
	if err != nil {
		return nil, err
	}
	q, t, err := e.question(lib, attemptID, idx)
	if err != nil {
		return nil, err
	}
	results := e.RunChecks(ctx, lib, t, q.Vars, 0)
	g := &store.Grade{At: time.Now(), Results: results, Total: len(results)}
	for _, r := range results {
		if r.Pass {
			g.Passed++
		}
	}
	return g, e.Store.SaveGrade(attemptID, idx, g)
}

type Summary struct {
	Score    float64 `json:"score"` // percent
	PassMark int     `json:"pass_mark"`
	Passed   bool    `json:"passed"`
	Graded   int     `json:"graded"` // questions checked at least once; 0 = never graded
}

// GradeAll grades every question of an attempt, in parallel batches.
func (e *Engine) GradeAll(ctx context.Context, attemptID int64) (*Summary, error) {
	qs, err := e.Store.Questions(attemptID)
	if err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	errs := make([]error, len(qs))
	for i, q := range qs {
		wg.Add(1)
		go func(i int, idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			_, errs[i] = e.Check(ctx, attemptID, idx)
		}(i, q.Idx)
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return e.Summary(attemptID)
}

func (e *Engine) Summary(attemptID int64) (*Summary, error) {
	a, err := e.Store.Attempt(attemptID)
	if err != nil {
		return nil, err
	}
	qs, err := e.Store.Questions(attemptID)
	if err != nil {
		return nil, err
	}
	s := &Summary{PassMark: a.PassMark}
	total := 0
	for _, q := range qs {
		total += q.Weight
		s.Score += q.Grade.Fraction() * float64(q.Weight)
		if q.Grade != nil {
			s.Graded++
		}
	}
	if total > 0 {
		s.Score = s.Score * 100 / float64(total)
	}
	s.Passed = s.Score >= float64(a.PassMark)
	return s, nil
}

// ------------------------------------------------------------------ rendering

type QuestionView struct {
	Idx      int          `json:"idx"`
	TaskID   string       `json:"task_id"`
	Title    string       `json:"title"`
	Domain   string       `json:"domain"`
	Weight   int          `json:"weight"`
	Node     string       `json:"node"`
	Warn     string       `json:"warn,omitempty"`
	Markdown string       `json:"markdown"`
	HTML     string       `json:"html"`
	Tips     string       `json:"tips,omitempty"`      // labs only
	TipsHTML string       `json:"tips_html,omitempty"` // labs only
	FastHTML string       `json:"fast_html,omitempty"` // labs only
	Flagged  bool         `json:"flagged"`
	Notes    string       `json:"notes"`
	Grade    *store.Grade `json:"grade,omitempty"`
	// lessons: Assisted = done for you with "Do this step for me";
	// Locked = an earlier step isn't solved or done for you yet.
	Assisted bool `json:"assisted,omitempty"`
	Locked   bool `json:"locked,omitempty"`
}

// stepDone: a lesson step counts as done once its last check passed fully, or
// it was done for you.
func stepDone(q *store.Question) bool {
	return q.Assisted || (q.Grade != nil && q.Grade.Total > 0 && q.Grade.Passed == q.Grade.Total)
}

var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

func (e *Engine) Questions(attemptID int64) ([]QuestionView, error) {
	lib, err := e.Library()
	if err != nil {
		return nil, err
	}
	qs, err := e.Store.Questions(attemptID)
	if err != nil {
		return nil, err
	}
	lab, lesson := false, false
	if a, err := e.Store.Attempt(attemptID); err == nil {
		lesson = a.Kind == "lesson"
		lab = a.Kind == "lab" || lesson
	}
	out := make([]QuestionView, 0, len(qs))
	locked := false
	for _, q := range qs {
		v := QuestionView{Idx: q.Idx, TaskID: q.TaskID, Domain: q.Domain, Weight: q.Weight, Flagged: q.Flagged, Notes: q.Notes, Grade: q.Grade,
			Assisted: q.Assisted, Locked: lesson && locked}
		if lesson && !stepDone(q) {
			locked = true // every step after the first unfinished one
		}
		if t, ok := lib.Tasks[q.TaskID]; ok {
			v.Title, v.Node, v.Warn = t.Title, t.Node, t.Warn
			mdText, err := content.Render("question", t.Question, lib.Data(t, q.Vars))
			if err != nil {
				mdText = "template error: " + err.Error()
			}
			v.Markdown = mdText
			var buf bytes.Buffer
			_ = md.Convert([]byte(mdText), &buf)
			v.HTML = buf.String()
			if lab && strings.TrimSpace(t.Tips) != "" {
				if tips, err := content.Render("tips", t.Tips, lib.Data(t, q.Vars)); err == nil {
					v.Tips, v.TipsHTML = tips, markdownHTML(tips)
				}
			}
			if lab && strings.TrimSpace(t.Fast) != "" {
				if fast, err := content.Render("fast", t.Fast, lib.Data(t, q.Vars)); err == nil {
					v.FastHTML = markdownHTML(fast)
				}
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func markdownHTML(s string) string {
	var buf bytes.Buffer
	_ = md.Convert([]byte(s), &buf)
	return buf.String()
}

// GeneralTips returns content/tips.md as markdown and HTML.
func (e *Engine) GeneralTips() (string, string, error) {
	lib, err := e.Library()
	if err != nil {
		return "", "", err
	}
	return lib.Tips, markdownHTML(lib.Tips), nil
}

func (e *Engine) Solution(attemptID int64, idx int) (string, error) {
	lib, err := e.Library()
	if err != nil {
		return "", err
	}
	q, t, err := e.question(lib, attemptID, idx)
	if err != nil {
		return "", err
	}
	return content.Render("solution", t.Solution, lib.Data(t, q.Vars))
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
