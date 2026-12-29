package e2e_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestJfmo_Import_DryThenApply(t *testing.T) {
	var (
		binary, root = build(t), t.TempDir()
		config       = filepath.Join(root, "config.yaml")
		dest         = root + "/movies/Inception (2010)/Inception (2010).mkv"
		yaml         = "directories:\n  downloads:\n    path: " + root + "/downloads\n  media:\n    movies: " + root + "/movies\n    tv: " + root + "/tv\n"
	)

	for _, dir := range []string{"downloads", "movies", "tv"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for path, content := range map[string]string{config: yaml, root + "/downloads/Inception.2010.mkv": "video"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(binary, "-c", config, "import").CombinedOutput()
	if _, statErr := os.Stat(dest); err != nil || statErr == nil || !strings.Contains(string(out), "1 would link") {
		t.Fatalf("dry run: %v\n%s", err, out)
	}
	out, err = exec.Command(binary, "-c", config, "import", "--apply").CombinedOutput()
	if _, statErr := os.Stat(dest); err != nil || statErr != nil {
		t.Fatalf("import --apply: %v, %v\n%s", err, statErr, out)
	}
}

func TestJfmo_CLI_ApplyIsNotForWatch(t *testing.T) {
	var exit *exec.ExitError

	if err := exec.Command(build(t), "watch", "--apply").Run(); !errors.As(err, &exit) || exit.ExitCode() != 2 {
		t.Errorf("watch --apply: %v", err)
	}
}

func build(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "jfmo")
	if out, err := exec.Command("go", "build", "-o", binary, "jfmo/cmd/jfmo").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return binary
}
