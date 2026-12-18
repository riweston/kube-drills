package web

import (
	"bytes"
	"os"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

// termHub owns one long-lived login shell on a pty. Every browser tab attaches
// to it: new tabs get the recent output replayed, so the shell survives page
// reloads without tmux. xterm.js keeps the scrollback itself, which gives the
// browser's native scrolling, selection and copy/paste.
type termHub struct {
	user string

	mu      sync.Mutex
	ptmx    *os.File
	cmd     *exec.Cmd
	replay  []byte
	clients map[chan []byte]struct{}
	size    pty.Winsize // what the shell currently thinks the screen is
	stopped bool
	onExit  func() // called once the shell exits, if set
}

const replayMax = 512 << 10 // recent output kept for tabs that (re)connect

func newTermHub(user string) *termHub {
	return &termHub{user: user, clients: map[chan []byte]struct{}{}}
}

// attach starts the shell if needed and registers a client. It returns the
// output so far and a channel of further output, closed when the shell exits
// or the client falls too far behind.
func (h *termHub) attach() ([]byte, chan []byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped && h.onExit != nil {
		return nil, nil, os.ErrClosed
	}
	h.stopped = false
	if h.ptmx == nil {
		if err := h.start(); err != nil {
			return nil, nil, err
		}
	}
	ch := make(chan []byte, 1024)
	h.clients[ch] = struct{}{}
	return bytes.Clone(h.replay), ch, nil
}

func (h *termHub) detach(ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[ch]; ok {
		delete(h.clients, ch)
		close(ch)
	}
}

// write sends input from a tab whose screen is ws. The tab being typed in
// owns the size: if another tab resized the shell since, it is switched back
// first, so bash never wraps lines for a width this tab isn't showing.
func (h *termHub) write(p []byte, ws pty.Winsize) error {
	h.mu.Lock()
	f := h.ptmx
	if f != nil && ws.Cols > 0 && ws != h.size {
		h.size = ws
		_ = pty.Setsize(f, &ws)
	}
	h.mu.Unlock()
	if f == nil {
		return os.ErrClosed
	}
	_, err := f.Write(p)
	return err
}

func (h *termHub) resize(ws pty.Winsize) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ptmx != nil && ws != h.size {
		h.size = ws
		_ = pty.Setsize(h.ptmx, &ws)
	}
}

// stop kills the shell; its clients are dropped once it exits.
func (h *termHub) stop() {
	h.mu.Lock()
	h.stopped = true
	cmd := h.cmd
	h.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

// start runs with h.mu held.
func (h *termHub) start() error {
	var cmd *exec.Cmd
	if h.user == "" || h.user == "root" {
		cmd = exec.Command("bash", "-l")
	} else {
		cmd = exec.Command("runuser", "-l", h.user)
	}
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	h.size = pty.Winsize{Cols: 120, Rows: 32}
	f, err := pty.StartWithSize(cmd, &h.size)
	if err != nil {
		return err
	}
	h.ptmx, h.cmd, h.replay = f, cmd, nil
	go h.pump(f, cmd)
	return nil
}

// pump copies shell output to the replay buffer and every client. When the
// shell exits (the user typed exit), clients are dropped; the next attach
// starts a fresh shell.
func (h *termHub) pump(f *os.File, cmd *exec.Cmd) {
	buf := make([]byte, 32<<10)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			chunk := bytes.Clone(buf[:n])
			h.mu.Lock()
			h.replay = append(h.replay, chunk...)
			if len(h.replay) > replayMax {
				cut := len(h.replay) - replayMax*3/4
				// start the replay on a line boundary, not mid escape sequence
				if i := bytes.IndexByte(h.replay[cut:], '\n'); i >= 0 {
					cut += i + 1
				}
				h.replay = append([]byte(nil), h.replay[cut:]...)
			}
			for ch := range h.clients {
				select {
				case ch <- chunk:
				default: // a stalled tab: drop it, it reconnects and replays
					delete(h.clients, ch)
					close(ch)
				}
			}
			h.mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	_ = cmd.Wait()
	_ = f.Close()
	h.mu.Lock()
	if h.ptmx == f {
		h.ptmx, h.cmd = nil, nil
	}
	for ch := range h.clients {
		delete(h.clients, ch)
		close(ch)
	}
	exit := h.onExit
	h.mu.Unlock()
	if exit != nil {
		exit()
	}
}
