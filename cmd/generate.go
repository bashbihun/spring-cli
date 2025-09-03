// cmd/generate.go
package cmd

import (
	"fmt"
	"log"

	"github.com/bashbihun/spring-cli/internal/config"
	"github.com/bashbihun/spring-cli/internal/generator"
	"github.com/spf13/cobra"
)

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate [project-name]",
	Short: "Generate a new Spring Boot project",
	Long: `Generate a new Spring Boot project with specified configuration.
You can use flags to specify project details or run in interactive mode.

Examples:
  spring-cli generate myapp
  spring-cli generate myapp -d web,jpa,security
  spring-cli generate myapp --type=gradle --language=kotlin
  spring-cli generate -i`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var projectName string
		if len(args) > 0 {
			projectName = args[0]
		}

		// Build configuration from flags or interactive input
		cfg, err := config.BuildConfig(cmd, projectName)
		if err != nil {
			log.Fatalf("❌ Error building config: %v", err)
		}

		// Validate configuration
		if err := validateConfig(cfg); err != nil {
			log.Fatalf("❌ Invalid configuration: %v", err)
		}

		// Generate the project
		gen := generator.New()
		err = gen.Generate(cfg)
		if err != nil {
			log.Fatalf("❌ Error generating project: %v", err)
		}
	},
}

// validateConfig validates the project configuration
func validateConfig(cfg *config.ProjectConfig) error {
	// Validate project name
	if cfg.ProjectName == "" {
		return fmt.Errorf("project name is required")
	}

	// Validate project type
	validTypes := []string{"maven", "gradle"}
	if !contains(validTypes, cfg.Type) {
		return fmt.Errorf("invalid project type: %s (valid: %v)", cfg.Type, validTypes)
	}

	// Validate language
	validLanguages := []string{"java", "kotlin", "groovy"}
	if !contains(validLanguages, cfg.Language) {
		return fmt.Errorf("invalid language: %s (valid: %v)", cfg.Language, validLanguages)
	}

	// Validate Java version
	validJavaVersions := []string{"8", "11", "17", "21"}
	if !contains(validJavaVersions, cfg.JavaVersion) {
		return fmt.Errorf("invalid Java version: %s (valid: %v)", cfg.JavaVersion, validJavaVersions)
	}

	// Validate Spring Boot version (basic format check)
	if cfg.SpringBootVersion == "" {
		return fmt.Errorf("Spring Boot version is required")
	}

	// Validate group ID format (basic check)
	if cfg.GroupID == "" {
		return fmt.Errorf("group ID is required")
	}

	return nil
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func init() {
	rootCmd.AddCommand(generateCmd)

	// Project configuration flags
	generateCmd.Flags().StringP("type", "t", "maven", "Project type (maven/gradle)")
	generateCmd.Flags().StringP("language", "l", "java", "Language (java/kotlin/groovy)")
	generateCmd.Flags().StringP("java-version", "j", "17", "Java version (8/11/17/21)")
	generateCmd.Flags().StringP("spring-boot-version", "s", "3.2.0", "Spring Boot version")
	generateCmd.Flags().StringP("group", "g", "com.example", "Group ID")
	generateCmd.Flags().StringP("package", "p", "", "Package name (default: same as group)")
	generateCmd.Flags().StringP("description", "", "", "Project description")
	generateCmd.Flags().StringSliceP("dependencies", "d", []string{}, "Dependencies (comma-separated)")
	generateCmd.Flags().BoolP("interactive", "i", false, "Interactive mode")
	generateCmd.Flags().StringP("output", "o", ".", "Output directory")

	// Add examples to help
	generateCmd.Example = `  # Generate a basic Maven project
  spring-cli generate myapp

  # Generate with specific dependencies
  spring-cli generate myapp -d web,jpa,security

  # Generate Gradle project with Kotlin
  spring-cli generate myapp --type=gradle --language=kotlin

  # Interactive mode
  spring-cli generate -i

  # Full configuration example
  spring-cli generate myapp \
    --type=maven \
    --language=java \
    --java-version=17 \
    --spring-boot-version=3.2.0 \
    --group=com.mycompany \
    --dependencies=web,jpa,security,actuator \
    --output=/path/to/projects`
}
