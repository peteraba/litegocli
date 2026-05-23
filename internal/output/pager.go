package output

import (
	"io"
	"os"
	"os/exec"
	"strings"
)

// maybePager returns a writer to render into and a `finish` function. When the
// pager is disabled the returned writer is the underlying renderer output and
// `finish` is a no-op. When enabled, a subprocess is spawned and its stdin is
// returned.
func (r *Renderer) maybePager() (io.Writer, func(), error) {
	if !r.pagerEnabled {
		return r.out, func() {}, nil
	}
	if f, ok := r.out.(*os.File); !ok || !isTTY(f) {
		// Don't waste time launching a pager if we're piped.
		return r.out, func() {}, nil
	}

	cmd := pagerCommand(r.cfg.Main.Pager)
	if cmd == nil {
		return r.out, func() {}, nil
	}
	cmd.Stdout = r.out
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return r.out, func() {}, nil
	}
	if err := cmd.Start(); err != nil {
		return r.out, func() {}, nil
	}
	finish := func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}
	return stdin, finish, nil
}

func pagerCommand(configured string) *exec.Cmd {
	candidates := []string{configured, os.Getenv("PAGER"), "less -SRXF"}
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		parts := strings.Fields(c)
		if _, err := exec.LookPath(parts[0]); err != nil {
			continue
		}
		return exec.Command(parts[0], parts[1:]...)
	}
	return nil
}

func isTTY(f *os.File) bool {
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}
