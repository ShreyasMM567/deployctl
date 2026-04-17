package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "deployctl",
	Short: "deployctl automates deploying an application from a .tar archive into a cluster",
	Long:  `deployctl orchestrates container build, image distribution, and Kubernetes deployment using Docker and Helm.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here
}
