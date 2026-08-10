package git

import (
	"os"
	"os/exec"
	"testing"
)

func TestParseRemote(t *testing.T) {
	cases := []struct {
		name        string
		url         string
		owner, repo string
		ok          bool
	}{
		{"ssh", "git@github.com:octo/repo.git", "octo", "repo", true},
		{"ssh no suffix", "git@github.com:octo/repo", "octo", "repo", true},
		{"https", "https://github.com/octo/repo.git", "octo", "repo", true},
		{"https no suffix", "https://github.com/octo/repo", "octo", "repo", true},
		{"https with token", "https://x-access-token@github.com/octo/repo.git", "octo", "repo", true},
		{"hyphenated", "git@github.com:my-org/my-repo.git", "my-org", "my-repo", true},
		{"non-github", "git@gitlab.com:octo/repo.git", "", "", false},
		{"garbage", "not a url", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			owner, repo, ok := parseRemote(c.url)
			if ok != c.ok || owner != c.owner || repo != c.repo {
				t.Fatalf("parseRemote(%q) = (%q, %q, %v), want (%q, %q, %v)",
					c.url, owner, repo, ok, c.owner, c.repo, c.ok)
			}
		})
	}
}

// initTestRepo creates a git repository with an initial commit on "main" and
// the given remotes, returning its path.
func initTestRepo(t *testing.T, remotes [][2]string) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	run("commit", "--allow-empty", "-m", "init")
	for _, r := range remotes {
		run("remote", "add", r[0], r[1])
	}
	return dir
}

func TestDetect(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	t.Run("upstream before origin", func(t *testing.T) {
		dir := initTestRepo(t, [][2]string{
			{"origin", "git@github.com:fork-owner/repo.git"},
			{"upstream", "git@github.com:upstream-owner/repo.git"},
		})
		infos := Detect(dir)
		if len(infos) != 2 {
			t.Fatalf("Detect returned %d infos, want 2: %v", len(infos), infos)
		}
		if infos[0].Owner != "upstream-owner" || infos[1].Owner != "fork-owner" {
			t.Fatalf("owners = [%s, %s], want [upstream-owner, fork-owner]", infos[0].Owner, infos[1].Owner)
		}
		for _, info := range infos {
			if info.Repo != "repo" || info.Branch != "main" || info.Root == "" {
				t.Fatalf("info = %+v, want repo=repo branch=main and non-empty root", info)
			}
		}
	})

	t.Run("origin only", func(t *testing.T) {
		dir := initTestRepo(t, [][2]string{
			{"origin", "https://github.com/octo/repo.git"},
		})
		infos := Detect(dir)
		if len(infos) != 1 || infos[0].Owner != "octo" {
			t.Fatalf("Detect = %v, want single octo/repo info", infos)
		}
	})

	t.Run("non-github upstream falls back to origin", func(t *testing.T) {
		dir := initTestRepo(t, [][2]string{
			{"origin", "git@github.com:octo/repo.git"},
			{"upstream", "git@gitlab.com:octo/repo.git"},
		})
		infos := Detect(dir)
		if len(infos) != 1 || infos[0].Owner != "octo" {
			t.Fatalf("Detect = %v, want single octo/repo info", infos)
		}
	})

	t.Run("identical remotes deduplicated", func(t *testing.T) {
		dir := initTestRepo(t, [][2]string{
			{"origin", "git@github.com:octo/repo.git"},
			{"upstream", "https://github.com/octo/repo.git"},
		})
		infos := Detect(dir)
		if len(infos) != 1 {
			t.Fatalf("Detect returned %d infos, want 1 after dedup: %v", len(infos), infos)
		}
	})

	t.Run("no remotes", func(t *testing.T) {
		dir := initTestRepo(t, nil)
		if infos := Detect(dir); infos != nil {
			t.Fatalf("Detect = %v, want nil", infos)
		}
	})

	t.Run("not a git repo", func(t *testing.T) {
		if infos := Detect(t.TempDir()); infos != nil {
			t.Fatalf("Detect = %v, want nil", infos)
		}
	})
}
