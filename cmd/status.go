package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/deployctl/internal/k8s"
)

var stNamespace string

var statusCmd = &cobra.Command{
	Use:   "status <app-name>",
	Short: "Show status of the deployment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		
		fmt.Printf("🔍 Checking Helm release status for %s...\n", name)
		if err := k8s.HelmStatus(name, stNamespace); err != nil {
			fmt.Printf("Warning: failed to get helm status: %v\n", err)
		}

		fmt.Printf("\n🔍 Checking Pods and Services for %s...\n", name)
		if err := k8s.GetStatus(name, stNamespace); err != nil {
			return fmt.Errorf("failed to get k8s resources status: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
	statusCmd.Flags().StringVarP(&stNamespace, "namespace", "n", "default", "Kubernetes namespace")
}
