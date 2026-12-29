/*
Copyright © 2026 Nicklas Jeppesen
*/
package cmd

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

const templateURL = "https://github.com/nicklasjeppesen/Going.git"

// newCmd represents the new command
var newCmd = &cobra.Command{
	Use: "new [projectname]",

	Args:  cobra.ExactArgs(1), // Require 1 parameters (projektnavnet)
	Short: "Creating a new going project",
	Long: `Create a new going project, you parse a project name after new, and then the 
	installer will do the rest for you`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// The arguments are fine, so an error from here is not about the usage
		cmd.SilenceUsage = true
		return newProject(templateURL, args[0])
	},
}

// newProject creates the project in a folder named projectName. It stops at the
// first error that leaves the project unusable.
func newProject(repoURL, projectName string) error {
	fmt.Printf("🔨 Building new project: %s...\n", projectName)

	// Initialize the spinner
	var s = getSpinner()
	s.Start() // Start animationen
	defer s.Stop()

	// Download the project. Nothing below may run if this fails: the folder can
	// then be one the user already had, and the next steps change its files.
	if err := downloadProject(repoURL, projectName); err != nil {
		return fmt.Errorf("could not download the project: %w", err)
	}

	// Update the status
	s.Suffix = " Configure files..."

	if err := configureProject(projectName); err != nil {
		return unfinishedError(projectName, err)
	}

	// The project works without the art command, so this is only a warning
	artErr := installGoingCli(projectName)

	if err := generateCert(projectName); err != nil {
		return unfinishedError(projectName, fmt.Errorf("could not create the certificate: %w", err))
	}

	// The project also works without git, so this is only a warning
	gitErr := initGit(projectName)

	// Stop the Spinner
	s.Stop()

	if artErr != nil {
		color.Yellow("⚠️  Could not install the art command: %v", artErr)
		color.Yellow("   Try again with: cd %s && go install ./cmd/cli/art", projectName)
	}
	if gitErr != nil {
		color.Yellow("⚠️  Could not create a git repository: %v", gitErr)
		color.Yellow("   Try again with: cd %s && git init -b main", projectName)
	}

	// Finish with a nice message
	color.Green("✨ Succes! run the following to  start")
	color.Cyan("  cd %s && go run main.go\n\n", projectName)
	return nil
}

// unfinishedError tells the user that the new folder is there, but is not usable.
func unfinishedError(projectName string, err error) error {
	return fmt.Errorf("%w\nThe project in %q is not finished. Delete the folder before you try again", err, projectName)
}

func downloadProject(repoURL, projectName string) error {
	// git refuses to clone into a folder that is not empty, and says so itself
	clone := exec.Command("git", "clone", "--depth", "1", "--progress", repoURL, projectName)
	clone.Stdout = os.Stdout
	clone.Stderr = os.Stderr
	return clone.Run()
}

// configureProject turns the downloaded template into the user's own project.
func configureProject(projectName string) error {
	// Remove .git folder
	if err := os.RemoveAll(filepath.Join(projectName, ".git")); err != nil {
		return fmt.Errorf("could not remove the .git folder of the template: %w", err)
	}

	// customize the project to the user
	if err := customizeProject(projectName); err != nil {
		return err
	}

	// Create an .env file
	if err := createEnvFile(projectName); err != nil {
		return fmt.Errorf("could not create the .env file: %w", err)
	}

	// Generate a new appKey
	if err := createAppKeyInEnv(filepath.Join(projectName, ".env")); err != nil {
		return fmt.Errorf("could not create the app key: %w", err)
	}
	return nil
}

// initGit gives the project its own git repository, without a commit. It does so
// even when the folder is already inside another repository: otherwise git uses
// that one, and shows its changes in the new project.
func initGit(projectName string) error {
	return runIn(projectName, "git", "init", "-b", "main")
}

// runIn runs a command in dir. The output is only shown if the command fails,
// as a part of the error.
func runIn(dir, name string, args ...string) error {
	command := exec.Command(name, args...)
	command.Dir = dir

	out, err := command.CombinedOutput()
	if output := strings.TrimSpace(string(out)); err != nil && output != "" {
		return fmt.Errorf("%w: %s", err, output)
	}
	return err
}

func getSpinner() *spinner.Spinner {

	// 9 er et "dots" tema. Der findes mange (prøv f.eks. 11, 14 eller 36)
	var spinnerDot int = 9
	s := spinner.New(spinner.CharSets[spinnerDot], 100*time.Millisecond)
	s.Suffix = "  Downloading your new going project..."
	s.Color("cyan")
	return s
}

func customizeProject(projectName string) error {
	if err := runIn(projectName, "go", "mod", "edit", "-module", projectName); err != nil {
		return fmt.Errorf("could not rename the module to %q: %w", projectName, err)
	}

	if err := runIn(projectName, "go", "mod", "tidy"); err != nil {
		return fmt.Errorf("could not tidy the dependencies: %w", err)
	}

	oldModuleName := "myapp" // current mod name, which appear in the files now

	if err := replaceInFiles(projectName, oldModuleName, projectName); err != nil {
		return fmt.Errorf("could not configure the files: %w", err)
	}
	return nil
}

func createEnvFile(projectPath string) error {

	examplePath := filepath.Join(projectPath, "example.env")
	envPath := filepath.Join(projectPath, ".env")

	input, err := os.ReadFile(examplePath)
	if err != nil {
		return err
	}

	// 0644 - (Read/Write for owner)
	err = os.WriteFile(envPath, input, 0644)
	if err != nil {
		return err
	}
	return nil
}

func createAppKeyInEnv(envFilePath string) error {
	newAppKey := generateRandomKey()
	content, err := os.ReadFile(envFilePath)
	if err != nil {
		return err
	}

	if !strings.Contains(string(content), "APP_KEY=") {
		return errors.New("there is no APP_KEY in the .env file")
	}

	newContent := strings.Replace(string(content), "APP_KEY=", "APP_KEY="+newAppKey, 1)
	return os.WriteFile(envFilePath, []byte(newContent), 0644)
}

func installGoingCli(projectName string) error {
	return runIn(projectName, "go", "install", "./cmd/cli/art")
}

func generateCert(projectName string) error {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return fmt.Errorf("could not find GOROOT with 'go env': %w", err)
	}

	goroot := strings.TrimSpace(string(out))
	scriptPath := filepath.Join(goroot, "src", "crypto", "tls", "generate_cert.go")

	return runIn(projectName, "go", "run", scriptPath, "--host=localhost")
}

func generateRandomKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func replaceInFiles(root, oldName, newName string) error {

	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip folders and symlinks: .claude/skills links to the folders in
		// .agents/skills, which Walk visits on their own, and reading a link
		// to a folder fails and stops the walk.
		if info.IsDir() || info.Mode()&os.ModeSymlink != 0 || strings.Contains(path, "/.git/") {
			return nil
		}

		read, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// replace the name
		newContent := strings.ReplaceAll(string(read), oldName, newName)

		// write the change back to the file
		err = os.WriteFile(path, []byte(newContent), info.Mode())
		if err != nil {
			return err
		}

		return nil
	})
}

func init() {
	rootCmd.AddCommand(newCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// newCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// newCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
