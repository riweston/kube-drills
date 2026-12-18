// Package web serves the practice UI: JSON API, a terminal over websocket and
// the embedded single-page app.
package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/creack/pty"

	"github.com/riweston/kube-drills/engine/internal/content"
	"github.com/riweston/kube-drills/engine/internal/engine"
	"github.com/riweston/kube-drills/engine/internal/store"
)

//go:embed static
var static embed.FS

type Server struct {
	E        *engine.Engine
	TermUser string // the lima user the terminal logs in as

	terms *terms
}

func (s *Server) Handler() http.Handler {
	s.terms = newTerms(s.TermUser)
	mux := http.NewServeMux()
	sub, _ := fs.Sub(static, "static")
	static := http.FileServer(http.FS(sub))
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// embedded files have no mtime, so make browsers revalidate after a redeploy
		w.Header().Set("Cache-Control", "no-cache")
		static.ServeHTTP(w, r)
	}))

	mux.HandleFunc("GET /api/library", s.library)
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/history", s.history)
	mux.HandleFunc("GET /api/tips", s.tips)
	mux.HandleFunc("GET /api/attempts/{id}", s.attempt)
	mux.HandleFunc("POST /api/labs/{task}/start", s.startLab)
	mux.HandleFunc("POST /api/exams/{exam}/start", s.startExam)
	mux.HandleFunc("POST /api/lessons/{lesson}/start", s.startLesson)
	mux.HandleFunc("POST /api/attempts/{id}/questions/{idx}/do", s.doStep)
	mux.HandleFunc("POST /api/attempts/{id}/questions/{idx}/check", s.check)
	mux.HandleFunc("GET /api/attempts/{id}/questions/{idx}/solution", s.solution)
	mux.HandleFunc("POST /api/attempts/{id}/questions/{idx}/reset", s.reset)
	mux.HandleFunc("POST /api/attempts/{id}/questions/{idx}/flag", s.flag)
	mux.HandleFunc("POST /api/attempts/{id}/questions/{idx}/notes", s.notes)
	mux.HandleFunc("POST /api/attempts/{id}/grade", s.grade)
	mux.HandleFunc("POST /api/attempts/{id}/end", s.end)
	mux.HandleFunc("POST /api/cluster/shutdown", s.shutdown)
	mux.HandleFunc("GET /api/term", s.term)
	mux.HandleFunc("GET /api/terms", s.termList)
	mux.HandleFunc("POST /api/terms", s.termAdd)
	mux.HandleFunc("DELETE /api/terms/{id}", s.termRemove)
	return guard(mux)
}

// guard: state-changing requests must carry X-CKA (a custom header forces a
// CORS preflight, so other sites can't drive the lab from your browser).
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Header.Get("X-CKA") == "" {
			http.Error(w, "missing X-CKA header", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	if errors.Is(err, engine.ErrBusy) {
		code = http.StatusConflict
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func ids(r *http.Request) (int64, int, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, 0, err
	}
	idx := 0
	if v := r.PathValue("idx"); v != "" {
		if idx, err = strconv.Atoi(v); err != nil {
			return 0, 0, err
		}
	}
	return id, idx, nil
}

// ------------------------------------------------------------------ library

type taskInfo struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Domain string   `json:"domain"`
	Weight int      `json:"weight"`
	Node   string   `json:"node"`
	Tags   []string `json:"tags,omitempty"`
	Pack   string   `json:"pack"`
	Checks int      `json:"checks"`
	Hidden bool     `json:"hidden,omitempty"`
	Lesson string   `json:"lesson,omitempty"`
}

type lessonInfo struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Blurb  string   `json:"blurb,omitempty"`
	Steps  []string `json:"steps"`
	Titles []string `json:"step_titles"`
	// Sections: headings over the steps; empty for a lesson without sections.
	Sections []content.LessonSection `json:"sections,omitempty"`
}

type examInfo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Duration    string `json:"duration"`
	Pass        int    `json:"pass"`
	Questions   int    `json:"questions"`
}

func (s *Server) library(w http.ResponseWriter, r *http.Request) {
	lib, err := s.E.Library()
	if err != nil {
		fail(w, err)
		return
	}
	out := struct {
		Domains any           `json:"domains"`
		Tasks   []taskInfo    `json:"tasks"`
		Exams   []examInfo    `json:"exams"`
		Lessons []lessonInfo  `json:"lessons"`
		Path    *content.Path `json:"path,omitempty"`
		Lint    []string      `json:"lint,omitempty"`
	}{Domains: content.Domains, Path: lib.Path, Lint: lib.Lint()}
	for _, id := range lib.Order {
		t := lib.Tasks[id]
		out.Tasks = append(out.Tasks, taskInfo{t.ID, t.Title, t.Domain, t.Weight, t.Node, t.Tags, t.Pack, len(t.Checks), t.Hidden, t.Lesson})
	}
	lessonIDs := make([]string, 0, len(lib.Lessons))
	for id := range lib.Lessons {
		lessonIDs = append(lessonIDs, id)
	}
	sort.Strings(lessonIDs)
	for _, id := range lessonIDs {
		ls := lib.Lessons[id]
		li := lessonInfo{ID: ls.ID, Title: ls.Title, Blurb: ls.Blurb, Steps: ls.Steps, Sections: ls.Sections}
		for _, sid := range ls.Steps {
			title := sid
			if t := lib.Tasks[sid]; t != nil {
				title = t.Title
			}
			li.Titles = append(li.Titles, title)
		}
		out.Lessons = append(out.Lessons, li)
	}
	for _, id := range lib.ExamIDs() {
		e := lib.Exams[id]
		out.Exams = append(out.Exams, examInfo{e.ID, e.Title, e.Description, e.DurationOrDefault().String(), e.Pass, len(e.Questions)})
	}
	writeJSON(w, out)
}

// ------------------------------------------------------------------ attempts

type attemptView struct {
	Attempt   *store.Attempt        `json:"attempt"`
	Questions []engine.QuestionView `json:"questions"`
	Progress  *engine.Progress      `json:"progress,omitempty"`
	Remaining *int64                `json:"remaining_s,omitempty"`
	Summary   *engine.Summary       `json:"summary,omitempty"`
}

func (s *Server) view(id int64) (*attemptView, error) {
	a, err := s.E.Store.Attempt(id)
	if err != nil {
		return nil, err
	}
	qs, err := s.E.Questions(id)
	if err != nil {
		return nil, err
	}
	v := &attemptView{Attempt: a, Questions: qs, Progress: s.E.Progress(id)}
	if a.Kind == "exam" && a.StartedAt != nil {
		left := a.Duration - int64(time.Since(*a.StartedAt).Seconds())
		v.Remaining = &left
	}
	if sum, err := s.E.Summary(id); err == nil {
		v.Summary = sum
	}
	return v, nil
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	a, err := s.E.Store.Current()
	if err != nil {
		fail(w, err)
		return
	}
	if a == nil {
		writeJSON(w, map[string]any{"attempt": nil})
		return
	}
	v, err := s.view(a.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, v)
}

func (s *Server) attempt(w http.ResponseWriter, r *http.Request) {
	id, _, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	v, err := s.view(id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, v)
}

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	as, err := s.E.Store.Attempts(100)
	if err != nil {
		fail(w, err)
		return
	}
	type row struct {
		*store.Attempt
		Summary *engine.Summary `json:"summary,omitempty"`
	}
	var rows []row
	for _, a := range as {
		sum, _ := s.E.Summary(a.ID)
		rows = append(rows, row{a, sum})
	}
	stats, err := s.E.Store.DomainStats()
	if err != nil {
		fail(w, err)
		return
	}
	tasks, err := s.E.Store.TaskStats()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]any{"attempts": rows, "domains": stats, "tasks": tasks})
}

func (s *Server) startLab(w http.ResponseWriter, r *http.Request) {
	a, err := s.E.StartLab(r.PathValue("task"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, a)
}

func (s *Server) startLesson(w http.ResponseWriter, r *http.Request) {
	a, err := s.E.StartLesson(r.PathValue("lesson"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, a)
}

func (s *Server) doStep(w http.ResponseWriter, r *http.Request) {
	id, idx, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	g, err := s.E.DoStep(r.Context(), id, idx)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, g)
}

func (s *Server) startExam(w http.ResponseWriter, r *http.Request) {
	a, err := s.E.StartExam(r.PathValue("exam"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, a)
}

func (s *Server) check(w http.ResponseWriter, r *http.Request) {
	id, idx, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	g, err := s.E.Check(r.Context(), id, idx)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, g)
}

func (s *Server) grade(w http.ResponseWriter, r *http.Request) {
	id, _, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	sum, err := s.E.GradeAll(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, sum)
}

func (s *Server) tips(w http.ResponseWriter, r *http.Request) {
	m, h, err := s.E.GeneralTips()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]string{"markdown": m, "html": h})
}

func (s *Server) solution(w http.ResponseWriter, r *http.Request) {
	id, idx, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	sol, err := s.E.Solution(id, idx)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]string{"solution": sol})
}

func (s *Server) reset(w http.ResponseWriter, r *http.Request) {
	id, idx, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.E.Reset(id, idx); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) flag(w http.ResponseWriter, r *http.Request) {
	id, idx, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	var body struct{ Flagged bool }
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := s.E.Store.SetFlag(id, idx, body.Flagged); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) notes(w http.ResponseWriter, r *http.Request) {
	id, idx, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	var body struct{ Notes string }
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := s.E.Store.SetNotes(id, idx, body.Notes); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) end(w http.ResponseWriter, r *http.Request) {
	id, _, err := ids(r)
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.E.End(id); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) shutdown(w http.ResponseWriter, r *http.Request) {
	if err := s.E.Shutdown(r.Context()); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// ------------------------------------------------------------------ terminal

// term bridges a websocket to the shared login shell (see termHub).
func (s *Server) term(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil) // default: same-origin only
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)

	id := r.URL.Query().Get("id")
	if id == "" {
		id = "1"
	}
	hub := s.terms.get(id)
	if hub == nil {
		_ = conn.Close(4404, "no such terminal")
		return
	}
	replay, out, err := hub.attach()
	if err != nil {
		_ = conn.Write(r.Context(), websocket.MessageText, []byte("failed to start shell: "+err.Error()))
		return
	}
	defer hub.detach(out)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() { // shell → browser
		defer cancel()
		if len(replay) > 0 && conn.Write(ctx, websocket.MessageBinary, replay) != nil {
			return
		}
		for chunk := range out {
			if conn.Write(ctx, websocket.MessageBinary, chunk) != nil {
				return
			}
		}
		conn.Close(websocket.StatusNormalClosure, "shell exited")
	}()
	var size pty.Winsize // this tab's screen
	for {                // browser → shell
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if typ == websocket.MessageText && strings.HasPrefix(string(data), "{") {
			var msg struct{ Cols, Rows uint16 }
			if json.Unmarshal(data, &msg) == nil && msg.Cols > 0 {
				size = pty.Winsize{Cols: msg.Cols, Rows: msg.Rows}
				hub.resize(size)
			}
			continue
		}
		if err := hub.write(data, size); err != nil {
			log.Printf("pty write: %v", err)
			return
		}
	}
}
