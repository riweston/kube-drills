package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/riweston/kube-drills/engine/internal/check"
	"github.com/riweston/kube-drills/engine/internal/content"
)

// SelftestResult says whether a task is solvable and its checks discriminate.
type SelftestResult struct {
	TaskID   string         `json:"task_id"`
	Skipped  bool           `json:"skipped,omitempty"`
	Err      string         `json:"error,omitempty"`
	Unsolved []check.Result `json:"unsolved"` // at least one must fail
	Solved   []check.Result `json:"solved"`   // all must pass
	Duration time.Duration  `json:"duration"`
}

func (r SelftestResult) OK() bool {
	if r.Skipped {
		return true
	}
	if r.Err != "" {
		return false
	}
	anyFail := false
	for _, c := range r.Unsolved {
		if !c.Pass {
			anyFail = true
		}
	}
	for _, c := range r.Solved {
		if !c.Pass {
			return false
		}
	}
	return anyFail && len(r.Solved) > 0
}

// Selftest runs setup → checks (expect failure) → solution.sh → checks
// (expect success) → cleanup for one task. log receives progress lines.
func (e *Engine) Selftest(ctx context.Context, lib *content.Library, t *content.Task, log func(string)) (res SelftestResult) {
	start := time.Now()
	res = SelftestResult{TaskID: t.ID}
	defer func() { res.Duration = time.Since(start).Round(time.Second) }()
	if !t.SelftestEnabled() {
		res.Skipped = true
		return res
	}
	vars := t.PickVars()
	fail := func(stage string, err error) SelftestResult {
		res.Err = fmt.Sprintf("%s: %v", stage, err)
		e.teardown(ctx, lib, t, vars)
		return res
	}
	log("cleanup")
	_ = e.runSteps(ctx, lib, t, vars, t.Cleanup, nil)
	log("setup")
	if err := prepareWorkDir(t.ID); err != nil {
		return fail("workdir", err)
	}
	if err := e.runSteps(ctx, lib, t, vars, t.Setup, nil); err != nil {
		return fail("setup", err)
	}
	if err := e.runSteps(ctx, lib, t, vars, t.LateSetup, nil); err != nil {
		return fail("late setup", err)
	}
	log("checks (unsolved)")
	res.Unsolved = e.RunChecks(ctx, lib, t, vars, 0)
	log("solution.sh")
	sol, err := content.Render("solution", t.Solution, lib.Data(t, vars))
	if err != nil {
		return fail("solution template", err)
	}
	env := e.checkEnv(lib, t, vars)
	if out, err := env.Bash(ctx, "set -eo pipefail\n"+sol); err != nil {
		return fail("solution.sh", fmt.Errorf("%v: %s", err, tail(out, 8)))
	}
	log("checks (solved)")
	res.Solved = e.RunChecks(ctx, lib, t, vars, 45*time.Second)
	log("teardown")
	e.teardown(ctx, lib, t, vars)
	return res
}

// Healthy waits up to timeout for the API server's /readyz.
func (e *Engine) Healthy(ctx context.Context, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		_, err := e.Kube.Clientset.Discovery().RESTClient().Get().AbsPath("/readyz").DoRaw(rctx)
		cancel()
		if err == nil {
			return true
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return false
		}
		time.Sleep(3 * time.Second)
	}
}

// SelftestLesson runs a lesson the way you'd do it: every step's setup in
// order, then for each step checks (expect failure) → solution.sh → checks
// (expect success), each step building on the last. One result per step.
func (e *Engine) SelftestLesson(ctx context.Context, lib *content.Library, ls *content.Lesson) []SelftestResult {
	start := time.Now()
	type step struct {
		t    *content.Task
		vars map[string]string
	}
	var steps []step
	for _, id := range ls.Steps {
		t := lib.Tasks[id]
		steps = append(steps, step{t, t.PickVars()})
	}
	res := make([]SelftestResult, len(steps))
	for i, st := range steps {
		res[i].TaskID = st.t.ID
	}
	teardown := func() {
		for i := len(steps) - 1; i >= 0; i-- {
			e.teardown(ctx, lib, steps[i].t, steps[i].vars)
		}
	}
	defer func() {
		teardown()
		d := time.Since(start).Round(time.Second)
		for i := range res {
			res[i].Duration = d
		}
	}()
	for _, st := range steps {
		_ = e.runSteps(ctx, lib, st.t, st.vars, st.t.Cleanup, nil)
	}
	for i, st := range steps {
		if err := prepareWorkDir(st.t.ID); err != nil {
			res[i].Err = "workdir: " + err.Error()
			return res
		}
		if err := e.runSteps(ctx, lib, st.t, st.vars, st.t.Setup, nil); err != nil {
			res[i].Err = "setup: " + err.Error()
			return res
		}
	}
	for i, st := range steps {
		res[i].Unsolved = e.RunChecks(ctx, lib, st.t, st.vars, 0)
		sol, err := content.Render("solution", st.t.Solution, lib.Data(st.t, st.vars))
		if err != nil {
			res[i].Err = "solution template: " + err.Error()
			return res
		}
		if out, err := e.checkEnv(lib, st.t, st.vars).Bash(ctx, "set -eo pipefail\n"+sol); err != nil {
			res[i].Err = fmt.Sprintf("solution.sh: %v: %s", err, tail(out, 8))
			for j := i + 1; j < len(res); j++ {
				res[j].Err = "not run: an earlier step failed"
			}
			return res
		}
		res[i].Solved = e.RunChecks(ctx, lib, st.t, st.vars, 45*time.Second)
	}
	return res
}
