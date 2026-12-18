// cka — CKA practice engine.
//
//	cka serve                      web UI + API (systemd runs this on cka-cp)
//	cka list                       tasks and exams
//	cka start <task>               start a lab (id or unique part of it)
//	cka exam <exam>                start an exam
//	cka q [n]                      show the current question
//	cka check [n]                  grade question n (default: 1 / the only one)
//	cka grade                      grade the whole attempt
//	cka tips [n]                   lab tips (or the general exam tips)
//	cka solution [n]               reference solution
//	cka status | end
//	cka lint                       validate all content
//	cka selftest [task...|--all]   setup → fail → solution → pass, for each task
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/riweston/kube-drills/engine/internal/check"
	"github.com/riweston/kube-drills/engine/internal/content"
	"github.com/riweston/kube-drills/engine/internal/engine"
	"github.com/riweston/kube-drills/engine/internal/kube"
	"github.com/riweston/kube-drills/engine/internal/store"
	"github.com/riweston/kube-drills/engine/internal/web"
)

var (
	contentDir = env("CKA_CONTENT", "/opt/cka/content")
	configPath = env("CKA_CONFIG", "/opt/cka/config.env")
	dbPath     = env("CKA_DB", "/var/lib/cka/cka.db")
	kubeconfig = env("CKA_KUBECONFIG", "/etc/kubernetes/admin.conf")
	addr       = env("CKA_ADDR", "127.0.0.1:7070")
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

const (
	bold  = "\x1b[1m"
	dim   = "\x1b[2m"
	red   = "\x1b[31m"
	green = "\x1b[32m"
	cyan  = "\x1b[36m"
	off   = "\x1b[0m"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "serve":
		err = serve(args)
	case "list", "ls":
		err = list(len(args) > 0 && args[0] == "--all")
	case "lint":
		err = lint()
	case "selftest":
		err = selftest(args)
	case "start", "lab":
		err = startLab(args)
	case "exam":
		err = startExam(args)
	case "q", "question":
		err = question(args)
	case "check":
		err = checkQ(args)
	case "grade":
		err = grade()
	case "solution", "sol":
		err = solution(args)
	case "tips", "tip", "hint":
		err = tips(args)
	case "status":
		err = status()
	case "end":
		err = end()
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(1)
	}
	if err != nil {
		log.Fatalf("%serror:%s %v", red, off, err)
	}
}

func usage() {
	fmt.Print(`cka — CKA practice engine

  cka list [--all]              tasks and exams (--all: include exam-only tasks)
  cka start <task>              start a lab (id, or any unique part of it)
  cka exam <exam>               start a timed exam
  cka q [n]                     show question n of the current attempt
  cka check [n]                 grade question n
  cka grade                     grade every question, show the score
  cka tips [n]                  lab tips: where to look, without the answer
  cka solution [n]              reference solution
  cka status | end

  cka lint                      validate content
  cka selftest [-j N] [task...|--all]
                                prove tasks are solvable and checks discriminate
                                (isolated tasks run N at a time, default 4)
  cka serve                     web UI on ` + addr + ` (http://localhost:7070 on the Mac)
`)
}

// ------------------------------------------------------------------ local

func newEngine() (*engine.Engine, error) {
	k, err := kube.New(kubeconfig)
	if err != nil {
		return nil, err
	}
	s, err := store.Open(dbPath)
	if err != nil {
		return nil, err
	}
	e := engine.New(contentDir, configPath, k, s)
	e.TermUser = termUser()
	return e, nil
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	a := fs.String("addr", addr, "listen address")
	user := fs.String("user", termUser(), "user the web terminal logs in as")
	_ = fs.Parse(args)
	e, err := newEngine()
	if err != nil {
		return err
	}
	e.TermUser = *user
	srv := &web.Server{E: e, TermUser: *user}
	log.Printf("cka web UI on http://%s (terminal user %s)", *a, *user)
	return http.ListenAndServe(*a, srv.Handler())
}

func termUser() string {
	if b, err := os.ReadFile("/var/lib/cka/user"); err == nil {
		return strings.TrimSpace(string(b))
	}
	return "root"
}

func list(all bool) error {
	lib, err := content.Load(contentDir, configPath)
	if err != nil {
		return err
	}
	for _, d := range content.Domains {
		printed := false
		for _, id := range lib.Order {
			t := lib.Tasks[id]
			if t.Domain != d.ID || (t.Hidden && !all) {
				continue
			}
			if !printed {
				fmt.Printf("\n%s%s%s %s(%d%%)%s\n", bold, d.Title, off, dim, d.Weight, off)
				printed = true
			}
			fmt.Printf("  %-34s %s\n", t.ID, t.Title)
		}
	}
	exams := lib.ExamIDs()
	if len(exams) > 0 {
		fmt.Printf("\n%sExams%s\n", bold, off)
		for _, id := range exams {
			e := lib.Exams[id]
			fmt.Printf("  %-34s %s %s(%d questions, %s)%s\n", id, e.Title, dim, len(e.Questions), e.DurationOrDefault(), off)
		}
	}
	fmt.Println()
	return nil
}

func lint() error {
	lib, err := content.Load(contentDir, configPath)
	if err != nil {
		return err
	}
	problems := lib.Lint()
	for _, p := range problems {
		fmt.Printf("  %s✘%s %s\n", red, off, p)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d problem(s)", len(problems))
	}
	fmt.Printf("%s✔%s %d tasks, %d exams — no problems\n", green, off, len(lib.Tasks), len(lib.Exams))
	return nil
}

func selftest(args []string) error {
	jobs := 4
	var names []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-j" && i+1 < len(args):
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 {
				return fmt.Errorf("-j wants a number ≥ 1")
			}
			jobs, i = n, i+1
		case strings.HasPrefix(a, "-j"):
			n, err := strconv.Atoi(strings.TrimPrefix(a, "-j"))
			if err != nil || n < 1 {
				return fmt.Errorf("-j wants a number ≥ 1")
			}
			jobs = n
		default:
			names = append(names, a)
		}
	}
	e, err := newEngine()
	if err != nil {
		return err
	}
	lib, err := e.Library()
	if err != nil {
		return err
	}
	if p := lib.Lint(); len(p) > 0 {
		return fmt.Errorf("lint failed (%d problems) — run cka lint", len(p))
	}
	// A unit is a task, or "lesson:<id>": a lesson's steps build on each
	// other, so they run together, in order.
	var ids []string
	seen := map[string]bool{}
	addUnit := func(id string) {
		if t := lib.Tasks[id]; t != nil && t.Lesson != "" {
			id = "lesson:" + t.Lesson
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(names) == 0 || names[0] == "--all" {
		for _, id := range lib.Order {
			addUnit(id)
		}
	} else {
		for _, a := range names {
			if _, ok := lib.Lessons[a]; ok {
				addUnit("lesson:" + a)
				continue
			}
			id, err := resolveTask(lib, a)
			if err != nil {
				return err
			}
			addUnit(id)
		}
	}
	exclusiveUnit := func(id string) bool {
		if l, ok := strings.CutPrefix(id, "lesson:"); ok {
			return lib.LessonExclusive(lib.Lessons[l])
		}
		return lib.Tasks[id].IsExclusive()
	}
	// Phase 1: tasks that only touch their own Namespaces run in parallel.
	// Phase 2: tasks that change shared state (nodes, control plane, CoreDNS…)
	// run one at a time.
	var isolated, exclusive []string
	for _, id := range ids {
		if exclusiveUnit(id) {
			exclusive = append(exclusive, id)
		} else {
			isolated = append(isolated, id)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	start := time.Now()
	var (
		mu   sync.Mutex
		bad  []string
		done int
	)
	total := len(ids)
	run := func(id string) {
		var buf bytes.Buffer
		ok := true
		if l, isLesson := strings.CutPrefix(id, "lesson:"); isLesson {
			for i, r := range e.SelftestLesson(ctx, lib, lib.Lessons[l]) {
				fmt.Fprintf(&buf, "  %sstep %d: %s%s\n", bold, i+1, r.TaskID, off)
				if !reportTask(&buf, r) {
					ok = false
				}
			}
		} else {
			ok = reportTask(&buf, e.Selftest(ctx, lib, lib.Tasks[id], func(string) {}))
		}
		mu.Lock()
		defer mu.Unlock()
		done++
		fmt.Printf("%s[%d/%d] %s%s\n%s", bold, done, total, id, off, buf.String())
		if !ok {
			bad = append(bad, id)
		}
	}
	if len(isolated) > 0 {
		fmt.Printf("%s▶ %d isolated task(s), %d at a time%s\n", cyan, len(isolated), jobs, off)
		sem := make(chan struct{}, jobs)
		var wg sync.WaitGroup
		for _, id := range isolated {
			if ctx.Err() != nil {
				break
			}
			wg.Add(1)
			sem <- struct{}{}
			go func(id string) {
				defer wg.Done()
				defer func() { <-sem }()
				run(id)
			}(id)
		}
		wg.Wait()
		if !e.Healthy(ctx, 3*time.Minute) {
			return fmt.Errorf("API server unhealthy after the parallel phase (failed so far: %s)", strings.Join(bad, ", "))
		}
	}
	if len(exclusive) > 0 {
		fmt.Printf("%s▶ %d exclusive task(s), one at a time%s\n", cyan, len(exclusive), off)
		for _, id := range exclusive {
			if ctx.Err() != nil {
				break
			}
			run(id)
			// a task that leaves the control plane down would fail every task after it
			if !e.Healthy(ctx, 3*time.Minute) {
				return fmt.Errorf("API server unhealthy after %s — stopping so later tasks don't fail in cascade (failed so far: %s)", id, strings.Join(bad, ", "))
			}
		}
	}
	elapsed := time.Since(start).Round(time.Second)
	if len(bad) > 0 {
		return fmt.Errorf("selftest failed (%s): %s", elapsed, strings.Join(bad, ", "))
	}
	fmt.Printf("%s✔ all %d task(s) passed selftest%s %s(%s)%s\n", green, total, off, dim, elapsed, off)
	return nil
}

// reportTask writes one task's selftest result; returns whether it passed.
func reportTask(w io.Writer, r engine.SelftestResult) bool {
	switch {
	case r.Skipped:
		fmt.Fprintf(w, "  %s– skipped (selftest: false)%s\n", dim, off)
		return true
	case r.Err != "":
		fmt.Fprintf(w, "  %s✘ %s%s\n", red, r.Err, off)
	default:
		printResults(w, "unsolved (should fail)", r.Unsolved, true)
		printResults(w, "solved (should pass)", r.Solved, false)
	}
	if r.OK() {
		fmt.Fprintf(w, "  %s✔ ok%s %s(%s)%s\n", green, off, dim, r.Duration, off)
		return true
	}
	fmt.Fprintf(w, "  %s✘ FAILED%s\n", red, off)
	return false
}

func printResults(w io.Writer, label string, rs []check.Result, unsolved bool) {
	fmt.Fprintf(w, "  %s:\n", label)
	for _, c := range rs {
		mark := green + "✔" + off
		if !c.Pass {
			mark = red + "✘" + off
		}
		line := fmt.Sprintf("    %s %s", mark, c.Name)
		if !c.Pass && c.Detail != "" && !unsolved {
			line += dim + " — " + c.Detail + off
		}
		fmt.Fprintln(w, line)
	}
}

func resolveTask(lib *content.Library, q string) (string, error) {
	if _, ok := lib.Tasks[q]; ok {
		return q, nil
	}
	var hits []string
	for _, id := range lib.Order {
		if strings.Contains(id, q) {
			hits = append(hits, id)
		}
	}
	if len(hits) > 1 { // prefer visible labs over hidden exam questions
		var visible []string
		for _, id := range hits {
			if !lib.Tasks[id].Hidden {
				visible = append(visible, id)
			}
		}
		if len(visible) == 1 {
			hits = visible
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return "", fmt.Errorf("no task matches %q — cka list", q)
	default:
		return "", fmt.Errorf("%q is ambiguous: %s", q, strings.Join(hits, ", "))
	}
}

// ------------------------------------------------------------------ via the server

var client = &http.Client{Timeout: 15 * time.Minute}

func api(method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, "http://"+addr+path, rd)
	req.Header.Set("X-CKA", "cli")
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("engine not reachable on %s (systemctl status cka-web): %w", addr, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		var e struct{ Error string }
		if json.Unmarshal(b, &e) == nil && e.Error != "" {
			return errors.New(e.Error)
		}
		return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

type stateView struct {
	Attempt   *store.Attempt        `json:"attempt"`
	Questions []engine.QuestionView `json:"questions"`
	Progress  *engine.Progress      `json:"progress"`
	Remaining *int64                `json:"remaining_s"`
	Summary   *engine.Summary       `json:"summary"`
}

func current() (*stateView, error) {
	var v stateView
	if err := api("GET", "/api/state", nil, &v); err != nil {
		return nil, err
	}
	if v.Attempt == nil {
		return nil, errors.New("nothing running — cka start <task> or cka exam <exam>")
	}
	return &v, nil
}

func waitReady(id int64) error {
	seen := 0
	for {
		var v stateView
		if err := api("GET", fmt.Sprintf("/api/attempts/%d", id), nil, &v); err != nil {
			return err
		}
		if v.Progress != nil {
			for ; seen < len(v.Progress.Lines); seen++ {
				fmt.Printf("  %s%s%s\n", dim, v.Progress.Lines[seen], off)
			}
		}
		switch v.Attempt.Status {
		case "active":
			return nil
		case "failed", "ended":
			msg := "setup failed"
			if v.Progress != nil && v.Progress.Err != "" {
				msg = v.Progress.Err
			}
			return errors.New(msg)
		}
		time.Sleep(time.Second)
	}
}

func startLab(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: cka start <task>")
	}
	lib, err := content.Load(contentDir, configPath)
	if err != nil {
		return err
	}
	id, err := resolveTask(lib, args[0])
	if err != nil {
		return err
	}
	var a store.Attempt
	if err := api("POST", "/api/labs/"+id+"/start", nil, &a); err != nil {
		return err
	}
	fmt.Printf("%ssetting up %s…%s\n", dim, id, off)
	if err := waitReady(a.ID); err != nil {
		return err
	}
	if err := question(nil); err != nil {
		return err
	}
	fmt.Printf("%swhen done: cka check   ·   hints: cka tips · stuck: cka solution%s\n", dim, off)
	return nil
}

func startExam(args []string) error {
	if len(args) != 1 || args[0] == "start" {
		if len(args) == 2 && args[0] == "start" { // tolerate "cka exam start mock1"
			args = args[1:]
		} else {
			return errors.New("usage: cka exam <exam-id>  (see cka list)")
		}
	}
	var a store.Attempt
	if err := api("POST", "/api/exams/"+args[0]+"/start", nil, &a); err != nil {
		return err
	}
	fmt.Printf("%spreparing %s — the clock starts when setup is done%s\n", dim, a.Title, off)
	if err := waitReady(a.ID); err != nil {
		return err
	}
	fmt.Printf("\n%s%s started.%s  cka q 1 · cka check <n> · cka grade · or http://localhost:7070\n", green+bold, a.Title, off)
	return nil
}

func pickIdx(args []string, v *stateView) (int, error) {
	if len(args) == 0 {
		if len(v.Questions) == 1 {
			return v.Questions[0].Idx, nil
		}
		return 0, errors.New("which question? e.g. cka check 3")
	}
	n, err := strconv.Atoi(args[0])
	if err != nil || n < 1 || n > len(v.Questions) {
		return 0, fmt.Errorf("no question %q", args[0])
	}
	return n, nil
}

func question(args []string) error {
	v, err := current()
	if err != nil {
		return err
	}
	if len(args) == 0 && len(v.Questions) > 1 {
		for _, q := range v.Questions {
			fmt.Printf("  Q%-3d %3d%%  %-8s %s\n", q.Idx, q.Weight, q.Node, q.Title)
		}
		return nil
	}
	idx, err := pickIdx(args, v)
	if err != nil {
		return err
	}
	q := v.Questions[idx-1]
	label := q.TaskID
	if v.Attempt.Kind == "exam" {
		label = fmt.Sprintf("Question %d", q.Idx)
	}
	fmt.Printf("\n%s━━ %s ━━%s %s%s%s  %s(%d%%, %s)%s\n", bold+cyan, label, off, bold, q.Title, off, dim, q.Weight, q.Domain, off)
	fmt.Printf("%sSolve this question on:%s ssh %s\n", dim, off, q.Node)
	if q.Warn != "" {
		fmt.Printf("⚠  %s\n", q.Warn)
	}
	fmt.Printf("\n%s\n", strings.TrimSpace(q.Markdown))
	return nil
}

func checkQ(args []string) error {
	v, err := current()
	if err != nil {
		return err
	}
	idx, err := pickIdx(args, v)
	if err != nil {
		return err
	}
	var g store.Grade
	if err := api("POST", fmt.Sprintf("/api/attempts/%d/questions/%d/check", v.Attempt.ID, idx), nil, &g); err != nil {
		return err
	}
	printGrade(&g)
	return nil
}

func printGrade(g *store.Grade) {
	for _, r := range g.Results {
		if r.Pass {
			fmt.Printf("  %s✔%s %s\n", green, off, r.Name)
		} else {
			fmt.Printf("  %s✘%s %s %s— %s%s\n", red, off, r.Name, dim, r.Detail, off)
		}
	}
	if g.Passed == g.Total {
		fmt.Printf("\n%sPASS%s %d/%d\n", green+bold, off, g.Passed, g.Total)
	} else {
		fmt.Printf("\n%s%d/%d%s checks passed\n", red+bold, g.Passed, g.Total, off)
	}
}

func grade() error {
	v, err := current()
	if err != nil {
		return err
	}
	fmt.Printf("%sgrading %d question(s)…%s\n", dim, len(v.Questions), off)
	var sum engine.Summary
	if err := api("POST", fmt.Sprintf("/api/attempts/%d/grade", v.Attempt.ID), nil, &sum); err != nil {
		return err
	}
	v, err = current()
	if err != nil {
		return err
	}
	for _, q := range v.Questions {
		p, t := 0, 0
		if q.Grade != nil {
			p, t = q.Grade.Passed, q.Grade.Total
		}
		score := 0.0
		if t > 0 {
			score = float64(p) / float64(t) * float64(q.Weight)
		}
		fmt.Printf("  Q%-3d %-50.50s %2d/%-2d %5.1f / %d\n", q.Idx, q.Title, p, t, score, q.Weight)
	}
	verdict := red + "FAIL" + off
	if sum.Passed {
		verdict = green + "PASS" + off
	}
	fmt.Printf("\nScore %s%.1f%%%s (pass %d%%) %s\n", bold, sum.Score, off, sum.PassMark, verdict)
	return nil
}

func solution(args []string) error {
	v, err := current()
	if err != nil {
		return err
	}
	idx, err := pickIdx(args, v)
	if err != nil {
		return err
	}
	var out struct{ Solution string }
	if err := api("GET", fmt.Sprintf("/api/attempts/%d/questions/%d/solution", v.Attempt.ID, idx), nil, &out); err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(out.Solution))
	return nil
}

// tips prints the current lab's tips, or the general exam tips.
func tips(args []string) error {
	if v, err := current(); err == nil && v.Attempt.Kind == "lab" && v.Attempt.Status != "ended" {
		idx, err := pickIdx(args, v)
		if err != nil {
			return err
		}
		if t := strings.TrimSpace(v.Questions[idx-1].Tips); t != "" {
			fmt.Printf("%sTips — %s%s\n\n%s\n", cyan, v.Questions[idx-1].Title, off, t)
			return nil
		}
	}
	var out struct{ Markdown string }
	if err := api("GET", "/api/tips", nil, &out); err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(out.Markdown))
	return nil
}

func status() error {
	v, err := current()
	if err != nil {
		return err
	}
	fmt.Printf("%s %q (%s, %d question(s))", v.Attempt.Kind, v.Attempt.Title, v.Attempt.Status, len(v.Questions))
	if v.Remaining != nil {
		if *v.Remaining > 0 {
			fmt.Printf(" — %dm left", *v.Remaining/60)
		} else {
			fmt.Printf(" — time is up")
		}
	}
	fmt.Println()
	return nil
}

func end() error {
	v, err := current()
	if err != nil {
		return err
	}
	return api("POST", fmt.Sprintf("/api/attempts/%d/end", v.Attempt.ID), nil, nil)
}
