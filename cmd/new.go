/*
Copyright © 2026 Nicklas Jeppesen
*/
package cmd

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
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

// newCmd represents the new command
var newCmd = &cobra.Command{
	Use: "new [projectname]",

	Args:  cobra.ExactArgs(1), // Require 1 parameters (projektnavnet)
	Short: "Creating a new going project",
	Long: `Create a new going project, you parse a project name after new, and then the 
	installer will do the rest for you`,
	Run: func(cmd *cobra.Command, args []string) {
		projectName := args[0]
		repoURL := "https://github.com/nicklasjeppesen/Going.git"

		fmt.Printf("🔨 Building new project: %s...\n", projectName)

		// Initialize the spinner
		var s = getSpinner()
		s.Start() // Start animationen

		// download the project
		downloadProject(repoURL, projectName, s)

		// Stop the spinner and update the status
		s.Suffix = " Configure files..."

		// Remove .git folder
		os.RemoveAll(projectName + "/.git")

		// customize the project to the user
		customizeProject(projectName)

		// Create an .env file
		createEnvFile(projectName)

		// Generate a new appKey
		createAppKeyInEnv(projectName + "/.env")

		installGoingCli(projectName)

		generateCert(projectName)

		// Stop the Spinner
		s.Stop()

		// Finish with a nice message
		color.Green("✨ Succes! run the following to  start")
		color.Cyan("  cd %s && go run main.go\n\n", projectName)

	},
}

func downloadProject(repoURL, projectName string, s *spinner.Spinner) {

	clone := exec.Command("git", "clone", "--depth", "1", "--progress", repoURL, projectName)
	clone.Stdout = os.Stdout
	clone.Stderr = os.Stderr
	err := clone.Run()

	if err != nil {
		s.Stop()
		color.Red("❌ ERROR: an error occur happen to download the project: %v", err)
		return
	}
}

func getSpinner() *spinner.Spinner {

	// 9 er et "dots" tema. Der findes mange (prøv f.eks. 11, 14 eller 36)
	var spinnerDot int = 9
	s := spinner.New(spinner.CharSets[spinnerDot], 100*time.Millisecond)
	s.Suffix = "  Downloading your new going project..."
	s.Color("cyan")
	return s
}

func customizeProject(projectName string) {
	replaces := exec.Command("go", "mod", "edit", "-module", projectName)
	replaces.Dir = projectName
	replaces.Run()

	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = projectName
	tidy.Run()

	oldModuleName := "myapp" // current mod name, which appear in the files now

	err := replaceInFiles(projectName, oldModuleName, projectName)
	if err != nil {
		fmt.Printf("❌ An error occur while configure the files :(, try again: %v\n", err)
		return
	}
}

func createEnvFile(projectPath string) error {

	examplePath := filepath.Join(projectPath, "example.env")
	envPath := filepath.Join(projectPath, ".env")

	if _, err := os.Stat(examplePath); os.IsNotExist(err) {
		return nil
	}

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

	newContent := strings.Replace(string(content), "APP_KEY=", "APP_KEY="+newAppKey, 1)
	return os.WriteFile(envFilePath, []byte(newContent), 0644)
}

func installGoingCli(projectName string) {

	tidy := exec.Command("go", "install", "./cmd/cli/art")
	tidy.Dir = projectName
	tidy.Run()
}

func generateCert(projectName string) {

	cmdEnv := exec.Command("go", "env", "GOROOT")
	var out bytes.Buffer
	cmdEnv.Stdout = &out

	if err := cmdEnv.Run(); err != nil {
		fmt.Printf("❌ Fail, try finding GOROOT by 'go env': %v\n", err)
		return
	}

	goroot := strings.TrimSpace(out.String())
	scriptPath := filepath.Join(goroot, "src", "crypto", "tls", "generate_cert.go")

	tidy := exec.Command("go", "run", scriptPath, "--host=localhost")
	tidy.Dir = projectName

	err := tidy.Run()
	if err != nil {
		fmt.Printf("❌ Error generating certificate: %v\n", err)
		return
	}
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
