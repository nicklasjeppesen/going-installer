/*
Copyright © 2026 Nicklas Jeppesen
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"
)

const modulePath = "github.com/nicklasjeppesen/going-installer"

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Args:  cobra.NoArgs,
	Short: "Update going-installer to the latest version",
	Long: `Finds the latest version of going-installer and installs it with "go install",
	if it is newer than the one you are running`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		current := currentVersion()

		latest, err := runGo("list", "-m", "-f", "{{.Version}}", modulePath+"@latest")
		if err != nil {
			return fmt.Errorf("could not find the latest version: %w", err)
		}

		if !isNewer(latest, current) {
			color.Green("✨ going-installer is already up to date (%s)", current)
			return nil
		}

		fmt.Printf("🔨 Updating going-installer: %s -> %s\n", current, latest)

		if _, err := runGo("install", modulePath+"@"+latest); err != nil {
			return fmt.Errorf("could not install %s: %w", latest, err)
		}

		color.Green("✨ Succes! going-installer is updated to %s", latest)
		warnIfOtherBinary()
		return nil
	},
}

// currentVersion is the version Go stamped into the running binary. It is
// "(devel)" when Go did not know the version, e.g. with "go run".
func currentVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// isNewer tells if latest should replace current. A current version that is not
// a real version, like "(devel)", is always replaced.
func isNewer(latest, current string) bool {
	return semver.Compare(latest, current) > 0
}

// runGo runs the go command and returns what it printed. It runs outside the
// current folder, so the go.mod or vendor folder of a project there is not used.
func runGo(args ...string) (string, error) {
	command := exec.Command("go", args...)
	command.Dir = os.TempDir()

	out, err := command.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return "", errors.New(strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// warnIfOtherBinary tells the user when the running binary is not the one
// "go install" replaced, e.g. a copy named "going", which is still the old one.
func warnIfOtherBinary() {
	installed, err := installedPath()
	if err != nil {
		return
	}
	running, err := os.Executable()
	if err != nil {
		return
	}

	installedInfo, err := os.Stat(installed)
	if err != nil {
		return
	}
	// os.Stat follows symlinks, so a link to the installed binary is fine
	runningInfo, err := os.Stat(running)
	if err == nil && os.SameFile(installedInfo, runningInfo) {
		return
	}

	color.Yellow("⚠️  The new version is in %s, but you are running %s, which is not updated", installed, running)
}

// installedPath is where "go install" puts going-installer.
func installedPath() (string, error) {
	bin, err := runGo("env", "GOBIN")
	if err != nil {
		return "", err
	}
	if bin == "" {
		gopath, err := runGo("env", "GOPATH")
		if err != nil {
			return "", err
		}
		paths := filepath.SplitList(gopath)
		if len(paths) == 0 {
			return "", errors.New("GOPATH is empty")
		}
		bin = filepath.Join(paths[0], "bin")
	}

	name := "going-installer"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(bin, name), nil
}

func init() {
	rootCmd.Version = currentVersion()
	rootCmd.AddCommand(updateCmd)
}
