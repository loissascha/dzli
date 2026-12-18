package steam

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

type Client struct {
	Executable string
	Output     io.Writer
}

func RequireLinux() error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("Steam setup and launching require Linux with native Steam (this binary is running on %s)", runtime.GOOS)
	}
	return nil
}

func RequireSupportedPlatform() error {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		return fmt.Errorf("Steam setup and launching require native Steam on Linux or Windows (running on %s)", runtime.GOOS)
	}
	return nil
}

func (c Client) Run(ctx context.Context, args ...string) error {
	if err := RequireSupportedPlatform(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// OpenWorkshop can also be called with a manually edited configuration.
	if runtime.GOOS == "windows" {
		if err := ValidateExecutable(c.Executable); err != nil {
			return err
		}
	}
	// Steam may keep its invocation alive when starting the client. Never kill
	// the shared Steam client when dzli exits or is cancelled.
	cmd := exec.Command(c.Executable, args...)
	cmd.Stdout, cmd.Stderr = c.Output, c.Output
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start Steam: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("Steam command failed: %w", err)
		}
		return nil
	case <-timer.C:
		return nil // Handoff only; game/Steam startup is not observable here.
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c Client) OpenWorkshop(ctx context.Context, id uint64) error {
	if id == 0 {
		return fmt.Errorf("invalid Workshop ID")
	}
	return c.Run(ctx, "steam://url/CommunityFilePage/"+strconv.FormatUint(id, 10))
}
