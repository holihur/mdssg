package site

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// HooksConfig runs commands around a build. Commands are executed through the
// platform shell, with the site root as working directory. They are intended
// for trusted site configuration only.
type HooksConfig struct {
	Pre     string `json:"pre"`
	Post    string `json:"post"`
	Timeout string `json:"timeout"`
}

// HookTimeout returns the configured hook timeout, or ten minutes.
func (c *Config) HookTimeout() time.Duration {
	if c.Hooks.Timeout != "" {
		if d, err := time.ParseDuration(c.Hooks.Timeout); err == nil && d > 0 {
			return d
		}
	}
	return 10 * time.Minute
}

func (c *Config) validateHooks() error {
	if c.Hooks.Timeout != "" {
		d, err := time.ParseDuration(c.Hooks.Timeout)
		if err != nil || d <= 0 {
			return fmt.Errorf("hooks.timeout must be a positive duration, got %q", c.Hooks.Timeout)
		}
	}
	return nil
}

func (c *Config) hookCommand(phase string) string {
	switch phase {
	case "pre":
		return strings.TrimSpace(c.Hooks.Pre)
	case "post":
		return strings.TrimSpace(c.Hooks.Post)
	default:
		return ""
	}
}

// runHook executes pre or post. Empty commands are a no-op. The command's
// stdout/stderr are connected to the build process so progress and failures
// are visible in CI logs.
func (c *Config) runHook(phase string) error {
	command := c.hookCommand(phase)
	if command == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), c.HookTimeout())
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "/bin/sh", "-c", command)
	}
	cmd.Dir = c.Root()
	env := make([]string, 0, len(os.Environ())+5)
	for _, item := range os.Environ() {
		if strings.HasPrefix(item, "MDSSG_") {
			continue
		}
		env = append(env, item)
	}
	cmd.Env = append(env,
		"MDSSG_PHASE="+phase,
		"MDSSG_HOOK="+phase,
		"MDSSG_SITE_DIR="+c.Root(),
		"MDSSG_OUTPUT_DIR="+c.OutputPath(),
		"MDSSG_CONFIG="+c.Path(),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("%s hook timed out after %s: %s", phase, c.HookTimeout(), command)
		}
		return fmt.Errorf("%s hook failed: %w", phase, err)
	}
	return nil
}
