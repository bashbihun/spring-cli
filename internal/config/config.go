// internal/config/config.go
package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

// ProjectConfig holds all configuration for generating a Spring Boot project
type ProjectConfig struct {
	ProjectName       string
	Type              string // maven/gradle
	Language          string // java/kotlin/groovy
	JavaVersion       string
	SpringBootVersion string
	GroupID           string
	ArtifactID        string
	PackageName       string
	Dependencies      []string
	OutputDir         string
	Description       string
}

// BuildConfig creates a ProjectConfig from command flags or interactive input
func BuildConfig(cmd *cobra.Command, projectName string) (*ProjectConfig, error) {
	interactive, _ := cmd.Flags().GetBool("interactive")

	if interactive {
		return buildInteractiveConfig(projectName)
	}

	return buildFlagsConfig(cmd, projectName)
}

// buildFlagsConfig builds config from command line flags
func buildFlagsConfig(cmd *cobra.Command, projectName string) (*ProjectConfig, error) {
	if projectName == "" {
		return nil, fmt.Errorf("project name is required")
	}

	projectType, _ := cmd.Flags().GetString("type")
	language, _ := cmd.Flags().GetString("language")
	javaVersion, _ := cmd.Flags().GetString("java-version")
	springBootVersion, _ := cmd.Flags().GetString("spring-boot-version")
	groupID, _ := cmd.Flags().GetString("group")
	packageName, _ := cmd.Flags().GetString("package")
	dependencies, _ := cmd.Flags().GetStringSlice("dependencies")
	outputDir, _ := cmd.Flags().GetString("output")
	description, _ := cmd.Flags().GetString("description")

	if packageName == "" {
		packageName = groupID
	}

	if description == "" {
		description = fmt.Sprintf("Demo project for Spring Boot - %s", projectName)
	}

	return &ProjectConfig{
		ProjectName:       projectName,
		Type:              projectType,
		Language:          language,
		JavaVersion:       javaVersion,
		SpringBootVersion: springBootVersion,
		GroupID:           groupID,
		ArtifactID:        projectName,
		PackageName:       packageName,
		Dependencies:      dependencies,
		OutputDir:         filepath.Join(outputDir, projectName),
		Description:       description,
	}, nil
}

// buildInteractiveConfig builds config using interactive prompts
func buildInteractiveConfig(projectName string) (*ProjectConfig, error) {
	cfg := &ProjectConfig{}

	// Common dependencies options
	commonDeps := []string{
		"web - Spring Web (REST APIs, Spring MVC)",
		"data-jpa - Spring Data JPA (SQL databases)",
		"security - Spring Security",
		"actuator - Spring Boot Actuator (monitoring)",
		"devtools - Spring Boot DevTools (hot reload)",
		"lombok - Lombok (reduce boilerplate)",
		"mysql - MySQL Driver",
		"postgresql - PostgreSQL Driver",
		"h2 - H2 Database (in-memory)",
		"redis - Spring Data Redis",
		"mongodb - Spring Data MongoDB",
		"kafka - Spring for Apache Kafka",
		"validation - Validation (Bean Validation)",
		"mail - Java Mail Sender",
		"thymeleaf - Thymeleaf Template Engine",
	}

	questions := []*survey.Question{
		{
			Name: "projectName",
			Prompt: &survey.Input{
				Message: "Project name:",
				Default: projectName,
			},
			Validate: survey.Required,
		},
		{
			Name: "type",
			Prompt: &survey.Select{
				Message: "Project type:",
				Options: []string{"maven", "gradle"},
				Default: "maven",
			},
		},
		{
			Name: "language",
			Prompt: &survey.Select{
				Message: "Language:",
				Options: []string{"java", "kotlin", "groovy"},
				Default: "java",
			},
		},
		{
			Name: "javaVersion",
			Prompt: &survey.Select{
				Message: "Java version:",
				Options: []string{"8", "11", "17", "21"},
				Default: "17",
			},
		},
		{
			Name: "springBootVersion",
			Prompt: &survey.Input{
				Message: "Spring Boot version:",
				Default: "3.2.0",
			},
		},
		{
			Name: "groupID",
			Prompt: &survey.Input{
				Message: "Group ID:",
				Default: "com.example",
			},
		},
		{
			Name: "description",
			Prompt: &survey.Input{
				Message: "Description:",
				Default: "Demo project for Spring Boot",
			},
		},
		{
			Name: "dependencies",
			Prompt: &survey.MultiSelect{
				Message: "Dependencies (use space to select, enter to confirm):",
				Options: commonDeps,
			},
		},
	}

	answers := struct {
		ProjectName       string   `survey:"projectName"`
		Type              string   `survey:"type"`
		Language          string   `survey:"language"`
		JavaVersion       string   `survey:"javaVersion"`
		SpringBootVersion string   `survey:"springBootVersion"`
		GroupID           string   `survey:"groupID"`
		Description       string   `survey:"description"`
		Dependencies      []string `survey:"dependencies"`
	}{}

	err := survey.Ask(questions, &answers)
	if err != nil {
		return nil, fmt.Errorf("failed to get user input: %w", err)
	}

	// Process dependencies (extract key from "key - description" format)
	var deps []string
	for _, dep := range answers.Dependencies {
		parts := strings.Split(dep, " - ")
		if len(parts) > 0 {
			deps = append(deps, parts[0])
		}
	}

	cfg.ProjectName = answers.ProjectName
	cfg.Type = answers.Type
	cfg.Language = answers.Language
	cfg.JavaVersion = answers.JavaVersion
	cfg.SpringBootVersion = answers.SpringBootVersion
	cfg.GroupID = answers.GroupID
	cfg.ArtifactID = answers.ProjectName
	cfg.PackageName = answers.GroupID
	cfg.Dependencies = deps
	cfg.OutputDir = answers.ProjectName
	cfg.Description = answers.Description

	return cfg, nil
}

// GetClassName returns the main class name based on project name
func (cfg *ProjectConfig) GetClassName() string {
	name := strings.ReplaceAll(cfg.ProjectName, "-", "")
	name = strings.ReplaceAll(name, "_", "")
	if len(name) > 0 {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	return name + "Application"
}

// GetPackagePath returns the package path for file system
func (cfg *ProjectConfig) GetPackagePath() string {
	return strings.ReplaceAll(cfg.PackageName, ".", "/")
}
