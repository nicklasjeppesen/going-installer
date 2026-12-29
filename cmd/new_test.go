package cmd

import (
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// templateFiles is a small version of the real template, without dependencies.
func templateFiles() map[string]string {
	return map[string]string{
		"go.mod":              "module myapp\n\ngo 1.24\n",
		"main.go":             "package main\n\nimport \"myapp/docs\"\n\nfunc main() { docs.Register() }\n",
		"docs/docs.go":        "package docs\n\nfunc Register() {}\n",
		"cmd/cli/art/main.go": "package main\n\nfunc main() {}\n",
		"example.env":         "APP_NAME=Connect\nAPP_KEY=\nAPP_ENV=dev\n",
	}
}

// setup moves the test to an empty folder, and keeps the commands it runs away
// from the network and from the user's own git config and installed binaries.
func setup(t *testing.T) (gobin string) {
	t.Helper()
	gobin = t.TempDir()
	t.Setenv("GOBIN", gobin)
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Chdir(t.TempDir())
	return gobin
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func git(t *testing.T, dir string, args ...string) (output string) {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// templateRepo makes a local git repository to clone from.
func templateRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := t.TempDir()
	writeFiles(t, repo, files)
	git(t, repo, "init", "-q")
	git(t, repo, "add", ".")
	git(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "template")
	return repo
}

// readTree returns the content of every file below root, and an entry for every folder.
func readTree(t *testing.T, root string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			tree[path] = "folder"
			return nil
		}
		content, err := os.ReadFile(path)
		tree[path] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// git checks the folder before it uses the network, so this runs the real command.
func TestNewLeavesExistingFolderAlone(t *testing.T) {
	gobin := setup(t)
	writeFiles(t, "myproj", map[string]string{"notes.txt": "uses myapp\n"})
	git(t, "myproj", "init", "-q")
	before := readTree(t, "myproj")

	rootCmd.SetArgs([]string{"new", "myproj"})
	t.Cleanup(func() { rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err == nil {
		t.Error("expected an error when the folder already exists")
	}

	if after := readTree(t, "myproj"); !maps.Equal(before, after) {
		t.Errorf("the existing folder was changed\nbefore: %v\nafter: %v", before, after)
	}
	if installed, _ := os.ReadDir(gobin); len(installed) != 0 {
		t.Errorf("nothing should be installed, found %v", installed)
	}
}

func TestNewProject(t *testing.T) {
	gobin := setup(t)
	repo := templateRepo(t, templateFiles())

	if err := newProject(repo, "myproj"); err != nil {
		t.Fatal(err)
	}

	tree := readTree(t, "myproj")
	for path, content := range tree {
		if strings.Contains(content, "myapp") {
			t.Errorf("%s still uses myapp", path)
		}
	}
	for _, line := range strings.Split(tree[filepath.Join("myproj", ".env")], "\n") {
		if key, ok := strings.CutPrefix(line, "APP_KEY="); ok && len(key) != 32 {
			t.Errorf("APP_KEY is %q, expected 32 characters", key)
		}
	}
	for _, name := range []string{".env", "cert.pem", "key.pem"} {
		if tree[filepath.Join("myproj", name)] == "" {
			t.Errorf("%s is missing or empty", name)
		}
	}
	if installed, _ := os.ReadDir(gobin); len(installed) != 1 {
		t.Errorf("expected only art to be installed, found %v", installed)
	}
	if err := runIn("myproj", "go", "build", "-o", os.DevNull, "."); err != nil {
		t.Errorf("the new project does not build: %v", err)
	}
}

// The project is made inside another repository, which git would use if the
// project did not have its own.
func TestNewProjectHasItsOwnGitRepository(t *testing.T) {
	setup(t)
	repo := templateRepo(t, templateFiles())
	git(t, ".", "init", "-q")

	if err := newProject(repo, "myproj"); err != nil {
		t.Fatal(err)
	}

	if prefix := git(t, "myproj", "rev-parse", "--show-prefix"); prefix != "" {
		t.Fatalf("the project is the folder %q of another repository", prefix)
	}
	if branch := git(t, "myproj", "symbolic-ref", "--short", "HEAD"); branch != "main" {
		t.Errorf("the branch is %q, expected main", branch)
	}
	if refs := git(t, "myproj", "for-each-ref"); refs != "" {
		t.Errorf("the history of the template is still there: %s", refs)
	}
	if remotes := git(t, "myproj", "remote"); remotes != "" {
		t.Errorf("the remote of the template is still there: %s", remotes)
	}
}

func TestNewProjectWithoutGitInitIsOnlyAWarning(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake git is a shell script")
	}
	setup(t)
	repo := templateRepo(t, templateFiles())

	// A git that can do everything but init
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\n[ \"$1\" = init ] && exit 1\nexec '" + realGit + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if err := newProject(repo, "myproj"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := os.Stat(filepath.Join("myproj", ".git")); !os.IsNotExist(err) {
		t.Errorf("expected no .git folder, got error %v", err)
	}
}

func TestNewProjectReportsFailedSteps(t *testing.T) {
	tests := map[string]struct {
		projectName string
		change      func(files map[string]string)
		want        string // part of the error, empty when the project is still usable
	}{
		"go mod edit": {
			projectName: "my proj",
			want:        "could not rename the module",
		},
		"go mod tidy": {
			change: func(files map[string]string) {
				files["docs/docs.go"] = "package docs\n\nimport _ \"example.com/missing\"\n\nfunc Register() {}\n"
			},
			want: "could not tidy the dependencies",
		},
		"no example.env": {
			change: func(files map[string]string) { delete(files, "example.env") },
			want:   "could not create the .env file",
		},
		"no app key": {
			change: func(files map[string]string) { files["example.env"] = "APP_NAME=Connect\n" },
			want:   "could not create the app key",
		},
		"certificate": {
			// A folder with the name of the certificate is in the way
			change: func(files map[string]string) { files["cert.pem/keep"] = "" },
			want:   "could not create the certificate",
		},
		"art is only a warning": {
			change: func(files map[string]string) {
				files["cmd/cli/art/main.go"] = "package main\n\nfunc main() { missing() }\n"
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			setup(t)
			files := templateFiles()
			if test.change != nil {
				test.change(files)
			}
			projectName := test.projectName
			if projectName == "" {
				projectName = "myproj"
			}

			err := newProject(templateRepo(t, files), projectName)
			if test.want == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got error %v, expected it to contain %q", err, test.want)
			}
		})
	}
}
