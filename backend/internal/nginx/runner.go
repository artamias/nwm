package nginx

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// runner executes the only two privileged commands the application needs.
// Arguments are fixed in code; nothing from the API ever reaches a command line.
type runner struct {
	sudo, nginx, systemctl string
	useSudo                bool
}

func (r runner) run(ctx context.Context, bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	name := bin
	if r.useSudo {
		args = append([]string{"-n", bin}, args...)
		name = r.sudo
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C"}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// Test runs: nginx -t
func (r runner) Test(ctx context.Context) (string, error) { return r.run(ctx, r.nginx, "-t") }

// Reload runs: systemctl reload nginx
func (r runner) Reload(ctx context.Context) (string, error) {
	return r.run(ctx, r.systemctl, "reload", "nginx")
}
