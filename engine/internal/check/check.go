// Package check implements the declarative checks a task grades with.
//
// Every check has a name and exactly one type:
//
//	resource  get an object (or list) and evaluate a jq expression against it
//	can-i     RBAC: may a user/ServiceAccount do verb on resource?
//	probe     start a throwaway Pod with given labels and fetch a URL (allow/deny)
//	dns       resolve a name from inside the cluster
//	file      a file on cka-cp: equals / matches / lines (order-insensitive)
//	exec      run a command on a node: exit 0, optional equals / matches
//	script    escape hatch: bash with the helpers sourced, exit 0 = pass
//
// Any check may set timeout (e.g. 60s): it is retried every 2s until it
// passes or the timeout expires — for things that settle (rollouts, nodes).
package check

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/itchyny/gojq"
	authv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/yaml"

	"github.com/riweston/kube-drills/engine/internal/kube"
)

type Spec struct {
	Name     string    `json:"name"`
	Timeout  string    `json:"timeout,omitempty"`
	Resource *Resource `json:"resource,omitempty"`
	CanI     *CanI     `json:"can-i,omitempty"`
	Probe    *Probe    `json:"probe,omitempty"`
	DNS      *DNS      `json:"dns,omitempty"`
	File     *File     `json:"file,omitempty"`
	Exec     *Exec     `json:"exec,omitempty"`
	Script   string    `json:"script,omitempty"`
}

type Resource struct {
	Kind      string `json:"kind"` // kubectl-style: deploy, netpol, backups.data.cka.io
	Namespace string `json:"ns,omitempty"`
	Name      string `json:"name,omitempty"`     // empty: list
	Selector  string `json:"selector,omitempty"` // label selector for lists
	Expr      string `json:"expr,omitempty"`     // jq; empty = must exist
	Absent    bool   `json:"absent,omitempty"`   // pass if it does NOT exist (list: is empty)
}

type CanI struct {
	Verb     string `json:"verb"`
	Resource string `json:"resource"` // pods, deployments.apps, secrets
	// Subresource narrows it, e.g. log (pods/log), exec, scale.
	Subresource string   `json:"subresource,omitempty"`
	Namespace   string   `json:"ns,omitempty"`
	As          string   `json:"as"` // user, or system:serviceaccount:ns:name
	Groups      []string `json:"groups,omitempty"`
	Expect      string   `json:"expect,omitempty"` // yes (default) | no
}

type Probe struct {
	Namespace string            `json:"ns"`
	Labels    map[string]string `json:"labels,omitempty"`
	URL       string            `json:"url"`
	Expect    string            `json:"expect,omitempty"` // allow (default) | deny
	Match     string            `json:"match,omitempty"`  // regex the body must match (allow only)
}

type DNS struct {
	Name      string `json:"name"`
	IP        string `json:"ip"`
	Namespace string `json:"ns,omitempty"`
}

type File struct {
	Path    string   `json:"path"`
	Equals  string   `json:"equals,omitempty"`  // trimmed content
	Matches string   `json:"matches,omitempty"` // regex (multiline)
	Lines   []string `json:"lines,omitempty"`   // same set of non-empty trimmed lines, any order
}

type Exec struct {
	Node    string `json:"node,omitempty"` // default cka-cp
	Cmd     string `json:"cmd"`
	Equals  string `json:"equals,omitempty"`
	Matches string `json:"matches,omitempty"`
}

func (s Spec) kinds() int {
	n := 0
	for _, set := range []bool{s.Resource != nil, s.CanI != nil, s.Probe != nil, s.DNS != nil, s.File != nil, s.Exec != nil, s.Script != ""} {
		if set {
			n++
		}
	}
	return n
}

func (s Spec) Type() string {
	switch {
	case s.Resource != nil:
		return "resource"
	case s.CanI != nil:
		return "can-i"
	case s.Probe != nil:
		return "probe"
	case s.DNS != nil:
		return "dns"
	case s.File != nil:
		return "file"
	case s.Exec != nil:
		return "exec"
	case s.Script != "":
		return "script"
	}
	return "?"
}

func (s Spec) Validate() error {
	if s.Name == "" {
		return errors.New("name missing")
	}
	if s.kinds() != 1 {
		return errors.New("must have exactly one check type")
	}
	if s.Timeout != "" {
		if _, err := time.ParseDuration(s.Timeout); err != nil {
			return fmt.Errorf("timeout: %v", err)
		}
	}
	switch {
	case s.Resource != nil:
		if s.Resource.Kind == "" {
			return errors.New("resource.kind missing")
		}
		if s.Resource.Expr != "" {
			if _, err := gojq.Parse(s.Resource.Expr); err != nil && !strings.Contains(s.Resource.Expr, "{{") {
				return fmt.Errorf("resource.expr: %v", err)
			}
		}
	case s.CanI != nil:
		if s.CanI.Verb == "" || s.CanI.Resource == "" || s.CanI.As == "" {
			return errors.New("can-i needs verb, resource and as")
		}
	case s.Probe != nil:
		if s.Probe.Namespace == "" || s.Probe.URL == "" {
			return errors.New("probe needs ns and url")
		}
	case s.DNS != nil:
		if s.DNS.Name == "" || s.DNS.IP == "" {
			return errors.New("dns needs name and ip")
		}
	case s.File != nil:
		if s.File.Path == "" {
			return errors.New("file.path missing")
		}
	case s.Exec != nil:
		if s.Exec.Cmd == "" {
			return errors.New("exec.cmd missing")
		}
	}
	return nil
}

// Render applies the task's template data to every string in the spec.
func (s Spec) Render(data map[string]string) (Spec, error) {
	b, err := yaml.Marshal(s)
	if err != nil {
		return s, err
	}
	tpl, err := template.New(s.Name).Option("missingkey=error").Parse(string(b))
	if err != nil {
		return s, err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return s, err
	}
	var out Spec
	if err := yaml.Unmarshal(buf.Bytes(), &out); err != nil {
		return s, fmt.Errorf("after templating: %w", err)
	}
	return out, nil
}

type Result struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
}

// Env is what checks run against.
type Env struct {
	Kube        *kube.Client
	HelpersPath string   // content/lib/helpers.sh
	ScriptEnv   []string // TASK_ID=, D=, VAR_x=
	BusyboxImg  string
	MinTimeout  time.Duration // selftest: retry every check at least this long
}

// Run evaluates a rendered spec.
func Run(ctx context.Context, env *Env, s Spec) Result {
	res := Result{Name: s.Name, Type: s.Type()}
	timeout, _ := time.ParseDuration(s.Timeout)
	if env.MinTimeout > timeout {
		timeout = env.MinTimeout
	}
	deadline := time.Now().Add(timeout)
	for {
		err := runOnce(ctx, env, s)
		if err == nil {
			res.Pass = true
			res.Detail = ""
			return res
		}
		res.Detail = err.Error()
		if time.Now().After(deadline) || ctx.Err() != nil {
			return res
		}
		select {
		case <-ctx.Done():
			return res
		case <-time.After(2 * time.Second):
		}
	}
}

func runOnce(ctx context.Context, env *Env, s Spec) error {
	switch {
	case s.Resource != nil:
		return env.resource(ctx, s.Resource)
	case s.CanI != nil:
		return env.canI(ctx, s.CanI)
	case s.Probe != nil:
		return env.probe(ctx, s.Probe)
	case s.DNS != nil:
		return env.dns(ctx, s.DNS)
	case s.File != nil:
		return file(s.File)
	case s.Exec != nil:
		return env.exec(ctx, s.Exec)
	case s.Script != "":
		out, err := env.Bash(ctx, s.Script)
		if err != nil {
			return fmt.Errorf("script failed: %s", lastLine(out, err))
		}
		return nil
	}
	return errors.New("empty check")
}

// ---------------------------------------------------------------- resource

func (env *Env) resource(ctx context.Context, r *Resource) error {
	gvr, namespaced, err := env.Kube.Resolve(r.Kind)
	if err != nil {
		return err
	}
	ri := env.Kube.Dynamic.Resource(gvr)
	var obj any
	if r.Name != "" {
		var u interface{ UnstructuredContent() map[string]any }
		var getErr error
		if namespaced {
			u, getErr = ri.Namespace(r.Namespace).Get(ctx, r.Name, metav1.GetOptions{})
		} else {
			u, getErr = ri.Get(ctx, r.Name, metav1.GetOptions{})
		}
		if apierrors.IsNotFound(getErr) {
			if r.Absent {
				return nil
			}
			return fmt.Errorf("%s %s not found", r.Kind, nsName(r.Namespace, r.Name))
		}
		if getErr != nil {
			return getErr
		}
		if r.Absent {
			return fmt.Errorf("%s %s still exists", r.Kind, nsName(r.Namespace, r.Name))
		}
		obj = u.UnstructuredContent()
	} else {
		opts := metav1.ListOptions{LabelSelector: r.Selector}
		var list interface{ UnstructuredContent() map[string]any }
		var listErr error
		if namespaced && r.Namespace != "" {
			list, listErr = ri.Namespace(r.Namespace).List(ctx, opts)
		} else {
			list, listErr = ri.List(ctx, opts)
		}
		if listErr != nil {
			return listErr
		}
		content := list.UnstructuredContent()
		items, _ := content["items"].([]any)
		if r.Absent {
			if len(items) == 0 {
				return nil
			}
			return fmt.Errorf("%d %s still exist", len(items), r.Kind)
		}
		obj = content
	}
	if r.Expr == "" {
		return nil
	}
	return jqTruthy(r.Expr, normalize(obj))
}

// normalize round-trips through JSON so gojq sees plain types.
func normalize(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func jqTruthy(expr string, input any) error {
	q, err := gojq.Parse(expr)
	if err != nil {
		return fmt.Errorf("bad expression: %v", err)
	}
	iter := q.Run(input)
	got := false
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if e, isErr := v.(error); isErr {
			return fmt.Errorf("jq: %v", e)
		}
		got = true
		if v == nil || v == false {
			return fmt.Errorf("expression is false")
		}
	}
	if !got {
		return fmt.Errorf("expression produced nothing")
	}
	return nil
}

func nsName(ns, name string) string {
	if ns == "" {
		return name
	}
	return ns + "/" + name
}

// ---------------------------------------------------------------- can-i

func (env *Env) canI(ctx context.Context, c *CanI) error {
	gr := schema.ParseGroupResource(c.Resource)
	groups := append([]string{"system:authenticated"}, c.Groups...)
	if strings.HasPrefix(c.As, "system:serviceaccount:") {
		parts := strings.Split(c.As, ":")
		if len(parts) == 4 {
			groups = append(groups, "system:serviceaccounts", "system:serviceaccounts:"+parts[2])
		}
	}
	sar := &authv1.SubjectAccessReview{Spec: authv1.SubjectAccessReviewSpec{
		User:   c.As,
		Groups: groups,
		ResourceAttributes: &authv1.ResourceAttributes{
			Namespace: c.Namespace, Verb: c.Verb, Group: gr.Group, Resource: gr.Resource,
			Subresource: c.Subresource,
		},
	}}
	out, err := env.Kube.Clientset.AuthorizationV1().SubjectAccessReviews().Create(ctx, sar, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	want := c.Expect != "no"
	if out.Status.Allowed != want {
		verdict := map[bool]string{true: "allowed", false: "denied"}
		res := c.Resource
		if c.Subresource != "" {
			res += "/" + c.Subresource
		}
		return fmt.Errorf("%s %s %s in %q: %s, expected %s", c.As, c.Verb, res, c.Namespace, verdict[out.Status.Allowed], verdict[want])
	}
	return nil
}

// ---------------------------------------------------------------- probe + dns

// runPod starts a short-lived busybox Pod and returns its output and whether
// it exited 0.
func (env *Env) runPod(ctx context.Context, ns string, labels map[string]string, script string) (string, bool, error) {
	pods := env.Kube.Clientset.CoreV1().Pods(ns)
	if labels == nil {
		labels = map[string]string{"run": "cka-probe"}
	}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{GenerateName: "cka-probe-", Labels: labels},
		Spec: corev1.PodSpec{
			RestartPolicy:                 corev1.RestartPolicyNever,
			TerminationGracePeriodSeconds: ptr(int64(0)),
			// may run on the control plane, so grading still works while a
			// troubleshooting question has a worker NotReady
			Tolerations: []corev1.Toleration{{Key: "node-role.kubernetes.io/control-plane", Operator: corev1.TolerationOpExists, Effect: corev1.TaintEffectNoSchedule}},
			Containers: []corev1.Container{{
				Name: "probe", Image: env.BusyboxImg, Command: []string{"sh", "-c", script},
			}},
		},
	}
	created, err := pods.Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return "", false, err
	}
	defer pods.Delete(context.Background(), created.Name, metav1.DeleteOptions{GracePeriodSeconds: ptr(int64(0))})
	deadline := time.Now().Add(60 * time.Second)
	var phase corev1.PodPhase
	for time.Now().Before(deadline) {
		p, err := pods.Get(ctx, created.Name, metav1.GetOptions{})
		if err == nil {
			phase = p.Status.Phase
			if phase == corev1.PodSucceeded || phase == corev1.PodFailed {
				break
			}
		}
		select {
		case <-ctx.Done():
			return "", false, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	if phase != corev1.PodSucceeded && phase != corev1.PodFailed {
		return "", false, fmt.Errorf("probe pod did not finish (phase %s)", phase)
	}
	logs, _ := pods.GetLogs(created.Name, &corev1.PodLogOptions{}).DoRaw(ctx)
	return string(logs), phase == corev1.PodSucceeded, nil
}

func (env *Env) probe(ctx context.Context, p *Probe) error {
	out, ok, err := env.runPod(ctx, p.Namespace, p.Labels, "wget -qO- -T 3 "+shellQuote(p.URL))
	if err != nil {
		return err
	}
	from := p.Namespace
	if len(p.Labels) > 0 {
		from += " " + labelString(p.Labels)
	}
	if p.Expect == "deny" {
		if ok {
			return fmt.Errorf("%s → %s connected, expected it to be blocked", from, p.URL)
		}
		return nil
	}
	if !ok {
		return fmt.Errorf("%s → %s failed: %s", from, p.URL, lastLine(out, nil))
	}
	if p.Match != "" {
		if m, _ := regexp.MatchString(p.Match, out); !m {
			return fmt.Errorf("response from %s does not match %q", p.URL, p.Match)
		}
	}
	return nil
}

func (env *Env) dns(ctx context.Context, d *DNS) error {
	ns := d.Namespace
	if ns == "" {
		ns = "default"
	}
	out, _, err := env.runPod(ctx, ns, nil, "nslookup "+shellQuote(d.Name))
	if err != nil {
		return err
	}
	// answers come after the "Name:" line
	_, answers, found := strings.Cut(out, "Name:")
	if !found {
		return fmt.Errorf("%s did not resolve", d.Name)
	}
	if !regexp.MustCompile(`Address:?\s*` + regexp.QuoteMeta(d.IP) + `\b`).MatchString(answers) {
		return fmt.Errorf("%s did not resolve to %s", d.Name, d.IP)
	}
	return nil
}

// ---------------------------------------------------------------- file + exec

func file(f *File) error {
	b, err := os.ReadFile(f.Path)
	if err != nil {
		return fmt.Errorf("%s: %v", f.Path, errors.Unwrap(err))
	}
	content := string(b)
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("%s is empty", f.Path)
	}
	if f.Equals != "" && strings.TrimSpace(content) != strings.TrimSpace(f.Equals) {
		return fmt.Errorf("%s: got %q, want %q", f.Path, short(strings.TrimSpace(content)), f.Equals)
	}
	if f.Matches != "" {
		re, err := regexp.Compile("(?m)" + f.Matches)
		if err != nil {
			return err
		}
		if !re.MatchString(content) {
			return fmt.Errorf("%s does not match %q", f.Path, f.Matches)
		}
	}
	if len(f.Lines) > 0 {
		got := nonEmptyLines(content)
		want := append([]string(nil), f.Lines...)
		sort.Strings(got)
		sort.Strings(want)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			return fmt.Errorf("%s: lines %v, want %v", f.Path, got, want)
		}
	}
	return nil
}

func (env *Env) exec(ctx context.Context, e *Exec) error {
	cmd := e.Cmd
	if e.Node != "" && e.Node != "cka-cp" {
		cmd = "ssh -o BatchMode=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 -o LogLevel=ERROR root@" + e.Node + " " + shellQuote(e.Cmd)
	}
	out, err := env.Bash(ctx, cmd)
	where := e.Node
	if where == "" {
		where = "cka-cp"
	}
	if err != nil {
		return fmt.Errorf("on %s `%s` failed: %s", where, e.Cmd, lastLine(out, err))
	}
	got := strings.TrimSpace(out)
	if e.Equals != "" && got != e.Equals {
		return fmt.Errorf("on %s `%s`: got %q, want %q", where, e.Cmd, short(got), e.Equals)
	}
	if e.Matches != "" {
		if m, _ := regexp.MatchString("(?m)"+e.Matches, got); !m {
			return fmt.Errorf("on %s `%s`: output %q does not match %q", where, e.Cmd, short(got), e.Matches)
		}
	}
	return nil
}

// Bash runs a script with the helpers sourced; returns combined output.
func (env *Env) Bash(ctx context.Context, script string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	full := "source " + shellQuote(env.HelpersPath) + "\n" + script
	c := exec.CommandContext(cctx, "bash", "-c", full)
	c.Env = append(os.Environ(), env.ScriptEnv...)
	c.WaitDelay = 5 * time.Second // on cancel, don't wait for children holding the output pipe
	out, err := c.CombinedOutput()
	return string(out), err
}

// ---------------------------------------------------------------- utils

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func labelString(m map[string]string) string {
	var parts []string
	for k, v := range m {
		parts = append(parts, k+"="+v)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func lastLine(out string, err error) string {
	lines := nonEmptyLines(out)
	if len(lines) > 0 {
		return short(lines[len(lines)-1])
	}
	if err != nil {
		return err.Error()
	}
	return "no output"
}

func short(s string) string {
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}

func ptr[T any](v T) *T { return &v }
