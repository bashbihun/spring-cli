// internal/generator/generator.go
package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bashbihun/spring-cli/internal/config"
	"github.com/bashbihun/spring-cli/internal/templates"
)

// Generator handles project generation
type Generator struct {
	templateEngine *templates.Engine
}

// New creates a new generator instance
func New() *Generator {
	return &Generator{
		templateEngine: templates.NewEngine(),
	}
}

// Generate creates a new Spring Boot project based on configuration
func (g *Generator) Generate(cfg *config.ProjectConfig) error {
	fmt.Printf("🚀 Generating %s project: %s\n", cfg.Type, cfg.ProjectName)
	fmt.Printf("   Language: %s\n", cfg.Language)
	fmt.Printf("   Java Version: %s\n", cfg.JavaVersion)
	fmt.Printf("   Spring Boot: %s\n", cfg.SpringBootVersion)
	fmt.Printf("   Dependencies: %s\n", strings.Join(cfg.Dependencies, ", "))
	fmt.Printf("   Output: %s\n\n", cfg.OutputDir)

	// Check if directory already exists
	if _, err := os.Stat(cfg.OutputDir); err == nil {
		return fmt.Errorf("directory %s already exists", cfg.OutputDir)
	}

	// Create project directory
	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Generate project structure
	if err := g.generateProjectStructure(cfg); err != nil {
		return fmt.Errorf("failed to generate project structure: %w", err)
	}

	// Generate build file
	if err := g.generateBuildFile(cfg); err != nil {
		return fmt.Errorf("failed to generate build file: %w", err)
	}

	// Generate application files
	if err := g.generateApplicationFiles(cfg); err != nil {
		return fmt.Errorf("failed to generate application files: %w", err)
	}

	// Generate configuration files
	if err := g.generateConfigFiles(cfg); err != nil {
		return fmt.Errorf("failed to generate config files: %w", err)
	}

	// Generate additional files
	if err := g.generateAdditionalFiles(cfg); err != nil {
		return fmt.Errorf("failed to generate additional files: %w", err)
	}

	fmt.Println("✅ Project generated successfully!")
	g.printNextSteps(cfg)

	return nil
}

// generateProjectStructure creates the directory structure
func (g *Generator) generateProjectStructure(cfg *config.ProjectConfig) error {
	packagePath := cfg.GetPackagePath()

	dirs := []string{
		// Source directories
		fmt.Sprintf("src/main/%s/%s", cfg.Language, packagePath),
		"src/main/resources",
		"src/main/resources/static",
		"src/main/resources/templates",

		// Test directories
		fmt.Sprintf("src/test/%s/%s", cfg.Language, packagePath),
		"src/test/resources",
	}

	// Add Maven wrapper directories if Maven
	if cfg.Type == "maven" {
		dirs = append(dirs, ".mvn/wrapper")
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(cfg.OutputDir, dir)
		if err := os.MkdirAll(fullPath, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// generateBuildFile creates pom.xml or build.gradle
func (g *Generator) generateBuildFile(cfg *config.ProjectConfig) error {
	var templateName string
	var fileName string

	switch cfg.Type {
	case "maven":
		templateName = "pom.xml"
		fileName = "pom.xml"
	case "gradle":
		templateName = "build.gradle"
		fileName = "build.gradle"
		// Also create gradle wrapper files
		if err := g.generateGradleWrapper(cfg); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported project type: %s", cfg.Type)
	}

	content, err := g.templateEngine.Render(templateName, cfg)
	if err != nil {
		return fmt.Errorf("failed to render %s template: %w", templateName, err)
	}

	filePath := filepath.Join(cfg.OutputDir, fileName)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", fileName, err)
	}

	return nil
}

// generateApplicationFiles creates main application class and test
func (g *Generator) generateApplicationFiles(cfg *config.ProjectConfig) error {
	packagePath := cfg.GetPackagePath()
	className := cfg.GetClassName()

	// Generate main application class
	mainClassContent, err := g.templateEngine.Render("Application.java", cfg)
	if err != nil {
		return fmt.Errorf("failed to render application template: %w", err)
	}

	mainClassPath := filepath.Join(cfg.OutputDir, "src/main", cfg.Language, packagePath, className+".java")
	if err := os.WriteFile(mainClassPath, []byte(mainClassContent), 0644); err != nil {
		return fmt.Errorf("failed to write main application class: %w", err)
	}

	// Generate test class
	testClassContent, err := g.templateEngine.Render("ApplicationTests.java", cfg)
	if err != nil {
		return fmt.Errorf("failed to render test template: %w", err)
	}

	testClassPath := filepath.Join(cfg.OutputDir, "src/test", cfg.Language, packagePath, className+"Tests.java")
	if err := os.WriteFile(testClassPath, []byte(testClassContent), 0644); err != nil {
		return fmt.Errorf("failed to write test class: %w", err)
	}

	return nil
}

// generateConfigFiles creates application.properties/yml
func (g *Generator) generateConfigFiles(cfg *config.ProjectConfig) error {
	// Generate application.properties
	propsContent, err := g.templateEngine.Render("application.properties", cfg)
	if err != nil {
		return fmt.Errorf("failed to render properties template: %w", err)
	}

	propsPath := filepath.Join(cfg.OutputDir, "src/main/resources/application.properties")
	if err := os.WriteFile(propsPath, []byte(propsContent), 0644); err != nil {
		return fmt.Errorf("failed to write application.properties: %w", err)
	}

	// Also generate application.yml as alternative
	ymlContent, err := g.templateEngine.Render("application.yml", cfg)
	if err != nil {
		return fmt.Errorf("failed to render yml template: %w", err)
	}

	ymlPath := filepath.Join(cfg.OutputDir, "src/main/resources/application.yml.example")
	if err := os.WriteFile(ymlPath, []byte(ymlContent), 0644); err != nil {
		return fmt.Errorf("failed to write application.yml.example: %w", err)
	}

	return nil
}

// generateAdditionalFiles creates .gitignore, README.md, etc.
func (g *Generator) generateAdditionalFiles(cfg *config.ProjectConfig) error {
	// Generate .gitignore
	gitignoreContent, err := g.templateEngine.Render(".gitignore", cfg)
	if err != nil {
		return fmt.Errorf("failed to render gitignore template: %w", err)
	}

	gitignorePath := filepath.Join(cfg.OutputDir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte(gitignoreContent), 0644); err != nil {
		return fmt.Errorf("failed to write .gitignore: %w", err)
	}

	// Generate README.md
	readmeContent, err := g.templateEngine.Render("README.md", cfg)
	if err != nil {
		return fmt.Errorf("failed to render README template: %w", err)
	}

	readmePath := filepath.Join(cfg.OutputDir, "README.md")
	if err := os.WriteFile(readmePath, []byte(readmeContent), 0644); err != nil {
		return fmt.Errorf("failed to write README.md: %w", err)
	}

	return nil
}

// generateGradleWrapper creates gradle wrapper files
func (g *Generator) generateGradleWrapper(cfg *config.ProjectConfig) error {
	// Create gradle directory
	gradleDir := filepath.Join(cfg.OutputDir, "gradle/wrapper")
	if err := os.MkdirAll(gradleDir, 0755); err != nil {
		return fmt.Errorf("failed to create gradle wrapper directory: %w", err)
	}

	// Create gradlew script (basic version)
	gradlewContent := `#!/bin/bash
# Gradle wrapper script
exec gradle "$@"`

	gradlewPath := filepath.Join(cfg.OutputDir, "gradlew")
	if err := os.WriteFile(gradlewPath, []byte(gradlewContent), 0755); err != nil {
		return fmt.Errorf("failed to write gradlew: %w", err)
	}

	// Create gradlew.bat for Windows
	gradlewBatContent := `@echo off
gradle %*`

	gradlewBatPath := filepath.Join(cfg.OutputDir, "gradlew.bat")
	if err := os.WriteFile(gradlewBatPath, []byte(gradlewBatContent), 0644); err != nil {
		return fmt.Errorf("failed to write gradlew.bat: %w", err)
	}

	// Create gradle-wrapper.properties
	wrapperPropsContent := `distributionBase=GRADLE_USER_HOME
distributionPath=wrapper/dists
distributionUrl=https\://services.gradle.org/distributions/gradle-8.5-bin.zip
networkTimeout=10000
zipStoreBase=GRADLE_USER_HOME
zipStorePath=wrapper/dists`

	wrapperPropsPath := filepath.Join(gradleDir, "gradle-wrapper.properties")
	if err := os.WriteFile(wrapperPropsPath, []byte(wrapperPropsContent), 0644); err != nil {
		return fmt.Errorf("failed to write gradle-wrapper.properties: %w", err)
	}

	return nil
}

// printNextSteps prints helpful next steps for the user
func (g *Generator) printNextSteps(cfg *config.ProjectConfig) {
	fmt.Println("\n📋 Next Steps:")
	fmt.Printf("   cd %s\n", cfg.ProjectName)

	if cfg.Type == "maven" {
		fmt.Println("   ./mvnw spring-boot:run")
		fmt.Println("   # Or for testing:")
		fmt.Println("   ./mvnw test")
	} else {
		fmt.Println("   ./gradlew bootRun")
		fmt.Println("   # Or for testing:")
		fmt.Println("   ./gradlew test")
	}

	fmt.Println("\n🔧 Configuration:")
	fmt.Println("   - Edit src/main/resources/application.properties for configuration")
	fmt.Println("   - Check README.md for detailed setup instructions")

	if len(cfg.Dependencies) > 0 {
		fmt.Println("\n📦 Dependencies included:")
		for _, dep := range cfg.Dependencies {
			fmt.Printf("   - %s\n", dep)
		}
	}

	if hasDatabase(cfg.Dependencies) {
		fmt.Println("\n💾 Database:")
		fmt.Println("   - Configure your database connection in application.properties")
		if contains(cfg.Dependencies, "h2") {
			fmt.Println("   - H2 Console available at: http://localhost:8080/h2-console")
		}
	}

	fmt.Println("\n🚀 Your Spring Boot application will be available at: http://localhost:8080")
}

// Helper functions
func hasDatabase(deps []string) bool {
	dbDeps := []string{"data-jpa", "mysql", "postgresql", "h2", "mongodb", "redis"}
	for _, dep := range deps {
		if contains(dbDeps, dep) {
			return true
		}
	}
	return false
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
