// Package content loads tasks and exams from the content tree:
//
//	content/
//	  tasks/<anything>/<task-dir>/task.yaml   (+ question.md, solution.sh, files)
//	  tasks/<anything>/<lesson-dir>/lesson.yaml (a lesson: tasks done in order)
//	  exams/<id>.yaml
//	  lib/helpers.sh
//
// A task directory is self-contained, so adding a lab is adding a folder.
package content

import (
	"bytes"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"time"

	"sigs.k8s.io/yaml"

	"github.com/riweston/kube-drills/engine/internal/check"
)

// Domains of the CKA curriculum, in exam order, with their weights.
var Domains = []struct {
	ID, Title string
	Weight    int
}{
	{"cluster-architecture", "Cluster Architecture, Installation & Configuration", 25},
	{"workloads-scheduling", "Workloads & Scheduling", 15},
	{"services-networking", "Services & Networking", 20},
	{"storage", "Storage", 10},
	{"troubleshooting", "Troubleshooting", 30},
}

func knownDomain(d string) bool {
	for _, x := range Domains {
		if x.ID == d {
			return true
		}
	}
	return false
}

// Var is a template variable. With Choices, one is picked at random per
// attempt, so repeat attempts don't use identical names.
type Var struct {
	Default string   `json:"default,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Random  int      `json:"random,omitempty"` // N random digits (unique paths per attempt)
}

// Step is one setup/cleanup action. Exactly one field is set.
type Step struct {
	Namespaces []string `json:"namespaces,omitempty"` // delete + recreate
	Apply      string   `json:"apply,omitempty"`      // manifest file (templated), relative to the task dir
	Run        string   `json:"run,omitempty"`        // inline bash (templated)
	Script     string   `json:"script,omitempty"`     // bash file (templated), relative to the task dir
}

type Task struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Domain string   `json:"domain"`
	Weight int      `json:"weight"`
	Tags   []string `json:"tags,omitempty"`
	Node   string   `json:"node,omitempty"` // where to solve it (default cka-cp)
	Warn   string   `json:"warn,omitempty"`
	Hidden bool     `json:"hidden,omitempty"` // exam-only: not listed under Labs (no spoilers)
	// Exclusive: the task changes cluster-wide state (nodes, control plane,
	// CoreDNS, default StorageClass…) so it must not run alongside others.
	// Unset = inferred (see IsExclusive).
	Exclusive  *bool          `json:"exclusive,omitempty"`
	SetupOrder int            `json:"setup_order,omitempty"` // exams: higher runs later
	Selftest   *bool          `json:"selftest,omitempty"`    // false: skip in selftest (one-way tasks)
	Vars       map[string]Var `json:"vars,omitempty"`
	Setup      []Step         `json:"setup,omitempty"`
	LateSetup  []Step         `json:"late_setup,omitempty"` // exams: after every task's setup
	Cleanup    []Step         `json:"cleanup,omitempty"`
	Checks     []check.Spec   `json:"checks"`

	Dir      string `json:"-"`
	Pack     string `json:"pack"`             // first path element under tasks/
	Lesson   string `json:"lesson,omitempty"` // the lesson this task is a step of, if any
	Question string `json:"-"`                // raw question.md
	Solution string `json:"-"`                // raw solution.sh
	Tips     string `json:"-"`                // raw tips.md (optional; labs only, never shown in exams)
	Fast     string `json:"-"`                // raw fast.md: the quickest way to solve it, shown once solved
}

func (t *Task) SelftestEnabled() bool { return t.Selftest == nil || *t.Selftest }

// sharedStateHints are setup/solution fragments that touch state outside the
// task's own Namespaces.
var sharedStateHints = []string{
	"on $W", "on $CP", "$W1", "$W2", "cka-w1", "cka-w2", "/etc/kubernetes/manifests", "manifests/",
	"coredns", "sc_default", "w2_", "etcd_ctl", "etcdutl", "kubeadm", "helm repo", "priorityclass",
	"label node", "taint node", "systemctl",
}

// IsExclusive reports whether the task must run on its own. An explicit
// `exclusive:` wins; otherwise it is inferred from what the task does.
func (t *Task) IsExclusive() bool {
	if t.Exclusive != nil {
		return *t.Exclusive
	}
	if t.Node != "" && t.Node != "cka-cp" || len(t.Cleanup) > 0 || len(t.LateSetup) > 0 || t.SetupOrder != 0 {
		return true
	}
	for _, c := range t.Checks {
		if c.Exec != nil && c.Exec.Node != "" && c.Exec.Node != "cka-cp" {
			return true
		}
	}
	text := t.Solution
	for _, st := range t.Setup {
		text += "\n" + st.Run + "\n" + st.Apply
		if st.Script != "" {
			if b, err := os.ReadFile(filepath.Join(t.Dir, st.Script)); err == nil {
				text += "\n" + string(b)
			}
		}
	}
	for _, h := range sharedStateHints {
		if strings.Contains(text, h) {
			return true
		}
	}
	return false
}

// Lesson is a run of small tasks on one topic, done in order in one attempt.
// Each step builds on what the one before left in the cluster, so a step's
// setup only adds things: only the first step may (re)create Namespaces.
type Lesson struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Blurb string   `json:"blurb,omitempty"`
	Steps []string `json:"steps,omitempty"` // task ids, in order
	// Sections group the steps under headings, each ending in a checkpoint.
	// Give sections or steps; with sections, Steps is filled in from them.
	Sections []LessonSection `json:"sections,omitempty"`

	Dir string `json:"-"`
}

type LessonSection struct {
	Title string   `json:"title"`
	Steps []string `json:"steps"`
}

// LessonExclusive reports whether any step of the lesson changes shared state.
func (l *Library) LessonExclusive(ls *Lesson) bool {
	for _, id := range ls.Steps {
		if t := l.Tasks[id]; t != nil && t.IsExclusive() {
			return true
		}
	}
	return false
}

type ExamQuestion struct {
	Task   string `json:"task"`
	Weight int    `json:"weight,omitempty"` // overrides the task weight
}

type Exam struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description,omitempty"`
	Duration    string         `json:"duration"` // e.g. 120m
	Pass        int            `json:"pass"`     // percent
	Questions   []ExamQuestion `json:"questions"`
}

func (e *Exam) DurationOrDefault() time.Duration {
	d, err := time.ParseDuration(e.Duration)
	if err != nil || d <= 0 {
		return 2 * time.Hour
	}
	return d
}

type Library struct {
	Root    string
	Tasks   map[string]*Task
	Order   []string // task ids, sorted by domain then dir
	Exams   map[string]*Exam
	Lessons map[string]*Lesson
	Config  map[string]string // config.env
	Tips    string            // content/tips.md: general exam tips (optional)
	Path    *Path             // content/path.yaml: the guided learning path (optional)
}

// Path orders labs and exams into chapters that get harder as they go.
type Path struct {
	Title    string    `json:"title"`
	Chapters []Chapter `json:"chapters"`
}

type Chapter struct {
	ID    string     `json:"id"`
	Title string     `json:"title"`
	Blurb string     `json:"blurb,omitempty"`
	Steps []PathStep `json:"steps"`
}

// PathStep is one lab (Task), one lesson (Lesson) or one timed exam (Exam).
type PathStep struct {
	Task   string `json:"task,omitempty"`
	Lesson string `json:"lesson,omitempty"`
	Exam   string `json:"exam,omitempty"`
	Level  int    `json:"level"` // 1 intro, 2 core, 3 exam-level
	// Final marks a lab that pulls the drills before it together, solved from
	// memory: its task has no tips.md, and the levels after it start again.
	Final bool `json:"final,omitempty"`
	// Optional marks a step that's rarely tested: it shows on the path but
	// doesn't count towards progress and is never the next step.
	Optional bool `json:"optional,omitempty"`
}

// Load reads the whole content tree. configPath is config.env.
func Load(root, configPath string) (*Library, error) {
	lib := &Library{Root: root, Tasks: map[string]*Task{}, Exams: map[string]*Exam{}, Lessons: map[string]*Lesson{}, Config: map[string]string{}}
	if err := lib.loadConfig(configPath); err != nil {
		return nil, err
	}
	tasksDir := filepath.Join(root, "tasks")
	var dirs, lessonFiles []string
	err := filepath.WalkDir(tasksDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == "task.yaml" {
			dirs = append(dirs, filepath.Dir(p))
		}
		if !d.IsDir() && d.Name() == "lesson.yaml" {
			lessonFiles = append(lessonFiles, p)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		t, err := loadTask(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		rel, _ := filepath.Rel(tasksDir, dir)
		t.Pack = strings.SplitN(rel, string(filepath.Separator), 2)[0]
		if prev, dup := lib.Tasks[t.ID]; dup {
			return nil, fmt.Errorf("duplicate task id %q in %s and %s", t.ID, prev.Dir, dir)
		}
		lib.Tasks[t.ID] = t
		lib.Order = append(lib.Order, t.ID)
	}
	sort.Strings(lessonFiles)
	for _, f := range lessonFiles {
		var ls Lesson
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if err := yaml.UnmarshalStrict(b, &ls); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		ls.Dir = filepath.Dir(f)
		if len(ls.Sections) > 0 {
			if len(ls.Steps) > 0 {
				return nil, fmt.Errorf("%s: give sections or steps, not both", f)
			}
			for _, sec := range ls.Sections {
				ls.Steps = append(ls.Steps, sec.Steps...)
			}
		}
		if ls.ID == "" {
			ls.ID = filepath.Base(ls.Dir)
		}
		if prev, dup := lib.Lessons[ls.ID]; dup {
			return nil, fmt.Errorf("duplicate lesson id %q in %s and %s", ls.ID, prev.Dir, ls.Dir)
		}
		lib.Lessons[ls.ID] = &ls
		for _, id := range ls.Steps {
			if t := lib.Tasks[id]; t != nil && t.Lesson == "" {
				t.Lesson = ls.ID
			}
		}
	}
	domainIdx := map[string]int{}
	for i, d := range Domains {
		domainIdx[d.ID] = i
	}
	sort.SliceStable(lib.Order, func(i, j int) bool {
		a, b := lib.Tasks[lib.Order[i]], lib.Tasks[lib.Order[j]]
		if domainIdx[a.Domain] != domainIdx[b.Domain] {
			return domainIdx[a.Domain] < domainIdx[b.Domain]
		}
		return a.Dir < b.Dir
	})

	if b, err := os.ReadFile(filepath.Join(root, "tips.md")); err == nil {
		lib.Tips = string(b)
	}

	examFiles, _ := filepath.Glob(filepath.Join(root, "exams", "*.yaml"))
	for _, f := range examFiles {
		var e Exam
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if err := yaml.UnmarshalStrict(b, &e); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if e.ID == "" {
			e.ID = strings.TrimSuffix(filepath.Base(f), ".yaml")
		}
		if e.Pass == 0 {
			e.Pass = 66
		}
		lib.Exams[e.ID] = &e
	}
	if b, err := os.ReadFile(filepath.Join(root, "path.yaml")); err == nil {
		var p Path
		if err := yaml.UnmarshalStrict(b, &p); err != nil {
			return nil, fmt.Errorf("path.yaml: %w", err)
		}
		lib.Path = &p
	}
	return lib, nil
}

func loadTask(dir string) (*Task, error) {
	b, err := os.ReadFile(filepath.Join(dir, "task.yaml"))
	if err != nil {
		return nil, err
	}
	var t Task
	if err := yaml.UnmarshalStrict(b, &t); err != nil {
		return nil, err
	}
	if t.ID == "" {
		t.ID = filepath.Base(dir)
	}
	if t.Node == "" {
		t.Node = "cka-cp"
	}
	t.Dir = dir
	if q, err := os.ReadFile(filepath.Join(dir, "question.md")); err == nil {
		t.Question = string(q)
	}
	if s, err := os.ReadFile(filepath.Join(dir, "solution.sh")); err == nil {
		t.Solution = string(s)
	}
	if s, err := os.ReadFile(filepath.Join(dir, "tips.md")); err == nil {
		t.Tips = string(s)
	}
	if s, err := os.ReadFile(filepath.Join(dir, "fast.md")); err == nil {
		t.Fast = string(s)
	}
	return &t, nil
}

func (l *Library) loadConfig(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// config.env may hold several KEY=VAL; pairs per line
		for _, part := range strings.Split(line, ";") {
			part = strings.TrimSpace(part)
			if i := strings.Index(part, "#"); i >= 0 {
				part = strings.TrimSpace(part[:i])
			}
			k, v, ok := strings.Cut(part, "=")
			if !ok || strings.ContainsAny(k, " \t") {
				continue
			}
			l.Config[k] = strings.Trim(v, `"'`)
		}
	}
	return nil
}

// PickVars resolves a task's variables for one attempt.
func (t *Task) PickVars() map[string]string {
	out := map[string]string{}
	for k, v := range t.Vars {
		switch {
		case v.Random > 0:
			b := make([]byte, v.Random)
			for i := range b {
				b[i] = byte('0' + rand.IntN(10))
			}
			out[k] = string(b)
		case len(v.Choices) > 0:
			out[k] = v.Choices[rand.IntN(len(v.Choices))]
		default:
			out[k] = v.Default
		}
	}
	return out
}

// Data is the template context for a task attempt: config.env keys, the
// attempt's vars, plus id and dir.
func (l *Library) Data(t *Task, vars map[string]string) map[string]string {
	d := map[string]string{}
	for k, v := range l.Config {
		d[k] = v
	}
	for k, v := range vars {
		d[k] = v
	}
	d["id"] = t.ID
	d["dir"] = WorkDir(t.ID)
	return d
}

// WorkDir is where a task's user-facing files live.
func WorkDir(taskID string) string { return "/opt/course/" + taskID }

// Render executes a Go text/template against data.
func Render(name, text string, data map[string]string) (string, error) {
	tpl, err := template.New(name).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Lint returns every problem found in the library.
func (l *Library) Lint() []string {
	var problems []string
	add := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	for _, id := range l.Order {
		t := l.Tasks[id]
		where := filepath.Join(filepath.Base(filepath.Dir(t.Dir)), filepath.Base(t.Dir))
		if t.Title == "" {
			add("%s: title missing", where)
		}
		if !knownDomain(t.Domain) {
			add("%s: unknown domain %q", where, t.Domain)
		}
		if t.Weight <= 0 {
			add("%s: weight must be > 0", where)
		}
		if strings.TrimSpace(t.Question) == "" {
			add("%s: question.md missing or empty", where)
		}
		if strings.TrimSpace(t.Solution) == "" {
			add("%s: solution.sh missing or empty", where)
		}
		if len(t.Checks) == 0 {
			add("%s: no checks", where)
		}
		for name := range t.Vars {
			if name == "true" || name == "false" {
				add("%s: a var name parsed as a YAML boolean (y/n/yes/no/on/off): rename it", where)
			}
		}
		for i, c := range t.Checks {
			if err := c.Validate(); err != nil {
				add("%s: check %d (%s): %v", where, i+1, c.Name, err)
			}
		}
		for _, steps := range [][]Step{t.Setup, t.LateSetup, t.Cleanup} {
			for i, s := range steps {
				n := 0
				for _, set := range []bool{len(s.Namespaces) > 0, s.Apply != "", s.Run != "", s.Script != ""} {
					if set {
						n++
					}
				}
				if n != 1 {
					add("%s: step %d must set exactly one of namespaces/apply/run/script", where, i+1)
				}
				for _, f := range []string{s.Apply, s.Script} {
					if f != "" {
						if _, err := os.Stat(filepath.Join(t.Dir, f)); err != nil {
							add("%s: step %d: %s not found", where, i+1, f)
						}
					}
				}
			}
		}
		// every template must render with the default vars
		data := l.Data(t, t.PickVars())
		if _, err := Render("question", t.Question, data); err != nil {
			add("%s: question.md: %v", where, err)
		}
		for _, msg := range lintQuestion(t.Question) {
			add("%s: question.md: %s", where, msg)
		}
		if _, err := Render("solution", t.Solution, data); err != nil {
			add("%s: solution.sh: %v", where, err)
		}
		if _, err := Render("tips", t.Tips, data); err != nil {
			add("%s: tips.md: %v", where, err)
		}
		if _, err := Render("fast", t.Fast, data); err != nil {
			add("%s: fast.md: %v", where, err)
		}
		for i, c := range t.Checks {
			if _, err := c.Render(data); err != nil {
				add("%s: check %d: %v", where, i+1, err)
			}
		}
	}
	l.lintLessons(add)
	l.lintPath(add)
	ids := make([]string, 0, len(l.Exams))
	for id := range l.Exams {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		e := l.Exams[id]
		total := 0
		for _, q := range e.Questions {
			t, ok := l.Tasks[q.Task]
			if !ok {
				add("exam %s: unknown task %q", id, q.Task)
				continue
			}
			w := q.Weight
			if w == 0 {
				w = t.Weight
			}
			total += w
		}
		if total != 100 {
			add("exam %s: weights sum to %d, not 100", id, total)
		}
	}
	return problems
}

// ExamWeight returns the weight of a question within an exam.
func (l *Library) ExamWeight(q ExamQuestion) int {
	if q.Weight > 0 {
		return q.Weight
	}
	if t, ok := l.Tasks[q.Task]; ok {
		return t.Weight
	}
	return 0
}

// ExamIDs lists exams shortest first (warm-up before the full mocks), then by id.
func (l *Library) ExamIDs() []string {
	ids := make([]string, 0, len(l.Exams))
	for id := range l.Exams {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		di, dj := l.Exams[ids[i]].DurationOrDefault(), l.Exams[ids[j]].DurationOrDefault()
		if di != dj {
			return di < dj
		}
		return ids[i] < ids[j]
	})
	return ids
}

// lintLessons checks that lessons name real tasks, each task is in at most one
// lesson, and later steps don't wipe what earlier ones built.
func (l *Library) lintLessons(add func(string, ...any)) {
	ids := make([]string, 0, len(l.Lessons))
	for id := range l.Lessons {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		ls := l.Lessons[id]
		where := "lesson " + id
		if ls.Title == "" {
			add("%s: title missing", where)
		}
		if len(ls.Steps) < 2 {
			add("%s: a lesson needs at least 2 steps", where)
		}
		for i, sec := range ls.Sections {
			if sec.Title == "" || len(sec.Steps) == 0 {
				add("%s: section %d needs a title and at least one step", where, i+1)
			}
		}
		for i, sid := range ls.Steps {
			t, ok := l.Tasks[sid]
			if !ok {
				add("%s: unknown task %q", where, sid)
				continue
			}
			if t.Lesson != id {
				add("%s: task %s is already a step of lesson %s", where, sid, t.Lesson)
			}
			if len(t.Vars) > 0 {
				add("%s: step %s has vars; steps share names, so they can't pick their own", where, sid)
			}
			if strings.TrimSpace(t.Fast) == "" {
				add("%s: step %s has no fast.md", where, sid)
			}
			if i > 0 {
				for _, st := range t.Setup {
					if len(st.Namespaces) > 0 {
						add("%s: step %s recreates Namespaces, which would wipe the earlier steps' work", where, sid)
					}
				}
			}
		}
	}
}

// lintPath checks the guided path: known steps, sane levels, no repeats, and
// every lab listed under Labs has a place on it.
func (l *Library) lintPath(add func(string, ...any)) {
	if l.Path == nil {
		return
	}
	seen := map[string]string{}
	for _, c := range l.Path.Chapters {
		if c.ID == "" || c.Title == "" {
			add("path.yaml: a chapter needs id and title")
		}
		last := 0
		for i, st := range c.Steps {
			where := fmt.Sprintf("path.yaml: %s step %d", c.ID, i+1)
			key := ""
			switch {
			case st.Task != "" && st.Exam == "" && st.Lesson == "":
				if t, ok := l.Tasks[st.Task]; !ok {
					add("%s: unknown task %q", where, st.Task)
				} else if strings.TrimSpace(t.Fast) == "" {
					add("%s: task %s has no fast.md", where, st.Task)
				} else if t.Lesson != "" {
					add("%s: task %s is a step of lesson %s; put the lesson on the path", where, st.Task, t.Lesson)
				}
				key = "task " + st.Task
			case st.Lesson != "" && st.Task == "" && st.Exam == "":
				if _, ok := l.Lessons[st.Lesson]; !ok {
					add("%s: unknown lesson %q", where, st.Lesson)
				}
				key = "lesson " + st.Lesson
			case st.Exam != "" && st.Task == "" && st.Lesson == "":
				if _, ok := l.Exams[st.Exam]; !ok {
					add("%s: unknown exam %q", where, st.Exam)
				}
				key = "exam " + st.Exam
			default:
				add("%s: give exactly one of task, lesson or exam", where)
				continue
			}
			if prev, dup := seen[key]; dup {
				add("%s: %s is already in chapter %s", where, key, prev)
			}
			seen[key] = c.ID
			if st.Level < 1 || st.Level > 3 {
				add("%s: level must be 1, 2 or 3", where)
			}
			if st.Level < last {
				add("%s: level %d after level %d; steps should get harder", where, st.Level, last)
			}
			last = st.Level
			if st.Final {
				if st.Task == "" {
					add("%s: final is for labs, not exams", where)
				} else if t := l.Tasks[st.Task]; t != nil && strings.TrimSpace(t.Tips) != "" {
					add("%s: final lab %s is solved from memory, so it has no tips.md", where, st.Task)
				}
				last = 0 // the next section starts from intro again
			}
		}
	}
	for _, id := range l.Order {
		if t := l.Tasks[id]; !t.Hidden && t.Lesson == "" {
			if _, ok := seen["task "+id]; !ok {
				add("path.yaml: lab %s is not on the path", id)
			}
		}
	}
	for id := range l.Lessons {
		if _, ok := seen["lesson "+id]; !ok {
			add("path.yaml: lesson %s is not on the path", id)
		}
	}
}

// Numbered steps in a question start with what to do (see content/STYLE.md).
var stepVerbs = map[string]bool{}

func init() {
	for _, v := range strings.Fields(`add allow annotate apply approve back bind build change check
		configure connect create delete disable drain enable expose find fix generate give install join
		label list load make mark move prepare remove renew replace restore roll run save scale set switch
		take uncordon update upgrade upload write`) {
		stepVerbs[v] = true
	}
}

var (
	stepLine   = regexp.MustCompile(`^\s*\d+\.\s+(.*)`)
	stepLabel  = regexp.MustCompile(`^\*\*[^*]+\*\*\s*`)                    // "**CNI.** Write ..."
	stepPlace  = regexp.MustCompile(`^(?:In|On|Inside|Without)\s[^,]+,\s*`) // "In Namespace x, create ..."
	stepFirstW = regexp.MustCompile(`^[A-Za-z]+`)
)

func lintQuestion(q string) []string {
	var out []string
	for _, line := range strings.Split(q, "\n") {
		m := stepLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		rest := stepPlace.ReplaceAllString(stepLabel.ReplaceAllString(m[1], ""), "")
		w := strings.ToLower(stepFirstW.FindString(rest))
		if !stepVerbs[w] {
			out = append(out, fmt.Sprintf("step should start with what to do (Create, Write, Fix…): %q", strings.TrimSpace(line)))
		}
	}
	return out
}
