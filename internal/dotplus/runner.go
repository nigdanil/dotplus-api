package dotplus

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"dotplus-api/internal/model"
)

type Runner struct {
	BinPath string
}

func (r Runner) Execute(ctx context.Context, opts model.Options, csvPath, outDir, logoPath string) error {
	args := BuildArgs(r.BinPath, opts, csvPath, outDir, logoPath)

	timeout := 120
	if opts.TimeoutSec != nil && *opts.TimeoutSec > 0 && *opts.TimeoutSec <= 900 {
		timeout = *opts.TimeoutSec
	}

	ctx2, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx2, args[0], args[1:]...)
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start dotplus-cli: %w", err)
	}

	errLog, _ := io.ReadAll(io.LimitReader(stderr, 2*1024*1024))
	err := cmd.Wait()

	if ctx2.Err() == context.DeadlineExceeded {
		return fmt.Errorf("dotplus-cli timeout")
	}
	if err != nil {
		msg := strings.TrimSpace(string(errLog))
		if msg == "" {
			msg = "dotplus-cli failed"
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}
