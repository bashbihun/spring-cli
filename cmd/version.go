// cmd/version.go
package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	version   = "1.0.0"
	commit    = "dev"
	buildDate = "unknown"
	builtBy   = "unknown"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  `Print the version number and build information of spring-cli`,
	Run: func(cmd *cobra.Command, args []string) {
		verbose, _ := cmd.Flags().GetBool("verbose")

		if verbose {
			printVerboseVersion()
		} else {
			printSimpleVersion()
		}
	},
}

// printSimpleVersion prints just the version number
func printSimpleVersion() {
	fmt.Printf("Spring CLI v%s\n", version)
}

// printVerboseVersion prints detailed version information
func printVerboseVersion() {
	fmt.Printf("Spring CLI Version: %s\n", version)
	fmt.Printf("Git Commit: %s\n", commit)
	fmt.Printf("Build Date: %s\n", buildDate)
	fmt.Printf("Built By: %s\n", builtBy)
	fmt.Printf("Go Version: %s\n", runtime.Version())
	fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
}

func init() {
	rootCmd.AddCommand(versionCmd)

	// Add verbose flag
	versionCmd.Flags().BoolP("verbose", "v", false, "Show detailed version information")
}
