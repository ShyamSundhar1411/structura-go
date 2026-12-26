package domain

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func replacePlaceholders(content string, defaultImports []string, defaultBootstrapSetup []string) string {

	if strings.Contains(content, "{{CUSTOM_IMPORTS}}") {
		importBlock := "import (\n\t" + strings.Join(defaultImports, "\n\t") + "\n)"
		content = strings.ReplaceAll(content, "{{CUSTOM_IMPORTS}}", importBlock)
	}
	if strings.Contains(content, "{{CUSTOM_BOOTSTRAP_SETUP}}") && len(defaultBootstrapSetup) != 0 {
		importBlock := strings.Join(defaultBootstrapSetup, "\n\t")
		content = strings.ReplaceAll(content, "{{CUSTOM_BOOTSTRAP_SETUP}}", importBlock)
	} else {
		content = strings.ReplaceAll(content, "{{CUSTOM_BOOTSTRAP_SETUP}}", "")
	}
	return content
}
func createDependencyFiles(dependency Dependency, project *Project, generateCommands map[string]string) error {
	if dependency.Content == nil {
		fmt.Println("⚠️ No content for dependency:", dependency.Name)
		return nil
	}
	for folder, fileContent := range dependency.Content {
		var dirPath string
		switch folder {
		case "root":
			dirPath = project.Path
		case "app":
			dirPath = filepath.Join(project.Path, project.Name)
		default:
			dirPath = filepath.Join(project.Path, folder)
			if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
				return fmt.Errorf("❌ Failed to create directory %s: %v", dirPath, err)
			}
			fmt.Println("📂 Created/verified folder:", dirPath)
		}
		for fileName, content := range fileContent.Files {
			filePath := filepath.Join(dirPath, fileName)
			defaultImports := []string{`"fmt"`}
			defaultBootstrapSetup := []string{}
			if generateCommands["env"] == "y" {
				defaultImports = append(defaultImports, fmt.Sprintf(`"%s/bootstrap"`, project.PackageName))
				defaultBootstrapSetup = append(defaultBootstrapSetup, `app:=bootstrap.App()`)
				defaultBootstrapSetup = append(defaultBootstrapSetup, `env:=app.Env`)
				defaultBootstrapSetup = append(defaultBootstrapSetup, `fmt.Println(env.AppEnv)`)
			}
			switch generateCommands["serverType"] {
			case "gin":
				defaultImports = append(defaultImports, `"github.com/gin-gonic/gin"`)
			case "fiber":
				defaultImports = append(defaultImports, `"github.com/gofiber/fiber/v2"`)
			case "echo":
				defaultImports = append(defaultImports, `"github.com/labstack/echo/v4"`)
				defaultImports = append(defaultImports, `"net/http"`)
			case "chi":
				defaultImports = append(defaultImports, `"net/http"`)
				defaultImports = append(defaultImports, `"github.com/go-chi/chi/v5"`)
			}
			modifiedContent := replacePlaceholders(content, defaultImports, defaultBootstrapSetup)
			if err := os.WriteFile(filePath, []byte(modifiedContent), 0644); err != nil {
				return fmt.Errorf("❌ Failed to create file %s: %v", filePath, err)
			}
			fmt.Println("📄 Created/verified file:", filePath)
		}
	}
	return nil
}

func InstallDependencyPackages(project *Project, generateCommands map[string]string) error {
	projectRoot := filepath.Join(project.Path, project.Name)
	dependencies := project.Dependencies
	for _, dependency := range dependencies {
		cmd := exec.Command("go", "get", dependency.Source)
		cmd.Dir = projectRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("⚠️ Failed to install dependency %s: %v", dependency.Source, err)
		}
		if dependency.Content != nil {
			if err := createDependencyFiles(dependency, project, generateCommands); err != nil {
				return err
			}
		}
	}
	return nil
}
