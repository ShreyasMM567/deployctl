package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/deployctl/internal/k8s"
)

var rbNamespace string

var rollbackCmd = &cobra.Command{
	Use:   "rollback <app-name>",
	Short: "Rollback a deployment to a previous revision",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		fmt.Printf("⏪ Rolling back %s in namespace %s...\n", name, rbNamespace)
		if err := k8s.HelmRollback(name, rbNamespace); err != nil {
			return fmt.Errorf("failed to rollback: %w", err)
		}
		fmt.Println("✅ Rollback successful.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rollbackCmd)
	rollbackCmd.Flags().StringVarP(&rbNamespace, "namespace", "n", "default", "Kubernetes namespace")
}
