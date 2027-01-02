// Package host handles authenticated calls outside the candidate sandbox.
package host

import (
	"context"
	"os"
	"path/filepath"

	"smith/internal/process"
)

type Client struct{}

// Settings selects one operator-authorized repository and publishing login.
func (Client) Settings() (string, string) {
	repository, configured := os.LookupEnv("SMITH_REPOSITORY")
	if !configured {
		repository = "Sagoito/smith"
	}
	publisher, configured := os.LookupEnv("SMITH_PUBLISHER")
	if !configured && repository == "Sagoito/smith" {
		publisher = "Sagoito"
	}
	return repository, publisher
}

func githubEnv() []string {
	var env []string
	for _, key := range []string{"GH_CONFIG_DIR", "XDG_CONFIG_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}

func (Client) GitHub(ctx context.Context, input string, args ...string) ([]byte, error) {
	return process.WithEnv(ctx, input, githubEnv(), "gh", args...)
}

func (Client) Push(ctx context.Context, repository, index, ref, sha, previous string) error {
	// Use the checked gh login even if Git has another credential helper.
	// Keep Git's config search identical to origin validation. Only gh
	// needs the alternate config directory for its credential helper.
	env := []string{"GIT_INDEX_FILE=" + index, "GIT_TERMINAL_PROMPT=0"}
	dir := os.Getenv("GH_CONFIG_DIR")
	if root := os.Getenv("XDG_CONFIG_HOME"); dir == "" && root != "" {
		dir = filepath.Join(root, "gh")
	}
	if dir != "" {
		env = append(env, "GH_CONFIG_DIR="+dir)
	}
	// URL-specific settings take precedence over generic HTTP settings.
	http := "http.https://github.com/" + repository + ".git."
	_, err := process.WithEnv(ctx, "", env, "git",
		"-c", "credential.helper=", "-c", "credential.helper=!gh auth git-credential",
		"-c", http+"extraHeader=", "-c", http+"followRedirects=false",
		"-c", "push.followTags=false", "push", "--force-with-lease="+ref+":"+previous, "origin", sha+":"+ref)
	return err
}
