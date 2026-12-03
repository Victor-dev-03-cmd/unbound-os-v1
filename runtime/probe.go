package runtimekit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const outputLimit = 4096

var ErrMissing = errors.New("candidate executable not found")

type fixture struct {
	tool   string
	args   []string
	source string
}

func fixedFixture(id string) (fixture, bool) {
	switch id {
	case "python":
		return fixture{"python3", []string{"-I", "-S", "-c", "print(6 * 7)"}, ""}, true
	case "quickjs":
		return fixture{"qjs", []string{"-e", "console.log(6 * 7)"}, ""}, true
	case "tcc":
		return fixture{"tcc", []string{"-run", "fixture.c"}, "#include <stdio.h>\nint main(void) { printf(\"%d\\n\", 6*7); return 0; }\n"}, true
	case "esbuild":
		return fixture{"esbuild", []string{"--loader=ts", "--format=esm"}, ""}, true
	default:
		return fixture{}, false
	}
}

type cappedBuffer struct {
	b        bytes.Buffer
	overflow bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	remaining := outputLimit - b.b.Len()
	if n > remaining {
		b.overflow = true
		p = p[:remaining]
	}
	_, _ = b.b.Write(p)
	return n, nil
}

// Probe runs ONLY a built-in fixed fixture using a locally trusted tool on PATH.
// This is a manual diagnostic, not a sandbox or a student-code runner.
func Probe(ctx context.Context, id string) (string, error) {
	return runFixture(ctx, id, "")
}

func runFixture(ctx context.Context, id, metricsPath string) (string, error) {
	f, ok := fixedFixture(id)
	if !ok {
		return "", errors.New("unknown probe")
	}
	path, err := exec.LookPath(f.tool)
	if err != nil || !filepath.IsAbs(path) {
		return "", ErrMissing
	}
	dir, err := os.MkdirTemp("", "unbound-probe-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if f.source != "" {
		if err = os.WriteFile(filepath.Join(dir, "fixture.c"), []byte(f.source), 0600); err != nil {
			return "", err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := f.args
	if metricsPath != "" {
		args = append([]string{"-f", "%M %U %S", "-o", metricsPath, "--", path}, args...)
		path = timeTool
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=" + dir, "LANG=C.UTF-8"}
	cmd.WaitDelay = time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	if id == "esbuild" {
		cmd.Stdin = strings.NewReader("const answer: number = 42; console.log(answer);\n")
	}
	var out, stderr cappedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err = cmd.Run(); err != nil {
		return "", fmt.Errorf("fixture failed: %w", err)
	}
	if out.overflow || stderr.overflow {
		return "", errors.New("fixture output exceeded limit")
	}
	result := strings.TrimSpace(out.b.String())
	if id == "esbuild" {
		if !strings.Contains(result, "42") || strings.Contains(result, ": number") || !strings.Contains(result, "console.log") {
			return "", errors.New("unexpected transpilation output")
		}
	} else if result != "42" {
		return "", errors.New("unexpected fixture output")
	}
	return result, nil
}
