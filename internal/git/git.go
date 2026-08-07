// Package git detects the local repository context (root, branch) and the
// GitHub owner/repo of the "origin" remote.
package git

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// gitTimeout bounds each git invocation so a hung git process cannot block the
// caller indefinitely.
const gitTimeout = 10 * time.Second

// Info describes the git context of a workspace.
type Info struct {
	Root   string
	Branch string
	Owner  string
	Repo   string
}

func runGit(args []string, cwd string) string {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

var (
	sshRemoteRe   = regexp.MustCompile(`^git@github\.com:([^/]+)/([^/]+?)(?:\.git)?$`)
	httpsRemoteRe = regexp.MustCompile(`^https://(?:[^.@/]+@)?github\.com/([^/]+)/([^/]+?)(?:\.git)?$`)
)

func parseRemote(url string) (owner, repo string, ok bool) {
	if m := sshRemoteRe.FindStringSubmatch(url); m != nil {
		return m[1], m[2], true
	}
	if m := httpsRemoteRe.FindStringSubmatch(url); m != nil {
		return m[1], m[2], true
	}
	return "", "", false
}

// Detect inspects the git repository containing workspacePath and returns its
// Info, or nil if it is not a git repo or has no GitHub upstream/origin remote.
func Detect(workspacePath string) *Info {
	root := runGit([]string{"rev-parse", "--show-toplevel"}, workspacePath)
	if root == "" {
		return nil
	}
	branch := runGit([]string{"rev-parse", "--abbrev-ref", "HEAD"}, workspacePath)
	if branch == "" {
		return nil
	}

	for _, remote := range []string{"upstream", "origin"} {
		remoteURL := runGit([]string{"remote", "get-url", remote}, workspacePath)
		if remoteURL == "" {
			continue
		}

		owner, repo, ok := parseRemote(remoteURL)
		if ok {
			return &Info{
				Root:   root,
				Branch: branch,
				Owner:  owner,
				Repo:   repo,
			}
		}
	}

	return nil
}
