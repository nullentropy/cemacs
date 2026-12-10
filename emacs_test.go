package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestWheelMovesLikeArrowKeys(t *testing.T) {
	bin, err := exec.LookPath("emacs")
	if err != nil {
		t.Skip("emacs not on PATH")
	}
	probe := `(princ (mapconcat (lambda (ev)
  (setq unread-command-events nil)
  (call-interactively (key-binding (vector ev)))
  (format "%s=%S" ev unread-command-events))
  '(wheel-up wheel-down mouse-4 mouse-5) " "))`
	out, err := exec.Command(bin, "-Q", "--batch", "--eval", wheelForm, "--eval", probe).CombinedOutput()
	if err != nil {
		t.Fatalf("emacs: %v\n%s", err, out)
	}
	want := "wheel-up=(up) wheel-down=(down) mouse-4=(up) mouse-5=(down)"
	if got := strings.TrimSpace(string(out)); got != want {
		t.Fatalf("wheel events queue\n%s\nwant\n%s", got, want)
	}
}

func TestArgvIncludesWheelForm(t *testing.T) {
	argv := (&emacs{server: "s"}).argv("#000000")
	if !strings.Contains(argv[len(argv)-1], wheelForm) {
		t.Fatalf("argv does not install the wheel bindings: %q", argv)
	}
}

func TestThemeSendsBackground(t *testing.T) {
	bin, err := exec.LookPath("emacs")
	if err != nil {
		t.Skip("emacs not on PATH")
	}
	theme := `(progn (deftheme probe) (custom-theme-set-faces 'probe '(default ((t (:background "#123456"))))) (enable-theme 'probe))`
	out, err := exec.Command(bin, "-Q", "--batch", "--eval", bgForm("#282c34"), "--eval", theme).CombinedOutput()
	if err != nil {
		t.Fatalf("emacs: %v\n%s", err, out)
	}
	want := "\x1b]11;#282c34\x1b\\\x1b]11;#123456\x1b\\"
	if !strings.Contains(string(out), want) {
		t.Fatalf("emacs sent %q, want %q: the fallback before the theme, then the theme's background", out, want)
	}
}
