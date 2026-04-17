package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/deployctl/internal/k8s"
)

var lgNamespace string

var logsCmd = &cobra.Command{
	Use:   "logs <app-name>",
	Short: "Stream logs from a deployed application",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		
		fmt.Printf("📜 Streaming logs for %s in namespace %s...\n", name, lgNamespace)
		if err := k8s.Logs(name, lgNamespace); err != nil {
			return fmt.Errorf("failed to tail logs: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(logsCmd)
	logsCmd.Flags().StringVarP(&lgNamespace, "namespace", "n", "default", "Kubernetes namespace")
}
