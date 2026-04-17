package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/deployctl/internal/docker"
	"github.com/user/deployctl/internal/k8s"
	"github.com/user/deployctl/pkg/utils"
)

var (
	appName      string
	registry     string
	k3dCluster   string
	pushImage    bool
	dryRun       bool
	chartPath    string
	namespace    string
)

var deployCmd = &cobra.Command{
	Use:   "deploy <path-to-tar>",
	Short: "Deploy an application from a .tar archive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tarPath := args[0]
		
		fmt.Printf("🚀 Starting deployment of %s from %s\n", appName, tarPath)
		
		// 1. Extract tar to a temp directory
		tmpDir, err := os.MkdirTemp("", "deployctl-*")
		if err != nil {
			return fmt.Errorf("failed to create temp directory: %w", err)
		}
		defer os.RemoveAll(tmpDir)

		fmt.Printf("📦 Extracting archive to %s...\n", tmpDir)
		if err := utils.ExtractTar(tarPath, tmpDir); err != nil {
			return fmt.Errorf("failed to extract tar: %w", err)
		}

		// 2. Build Docker image
		tag := fmt.Sprintf("%d", time.Now().Unix())
		imageRef := appName
		if registry != "" {
			imageRef = fmt.Sprintf("%s/%s", registry, appName)
		}
		imageWithTag := fmt.Sprintf("%s:%s", imageRef, tag)

		fmt.Printf("🏗️ Building Docker image %s...\n", imageWithTag)
		if err := docker.Build(tmpDir, imageWithTag); err != nil {
			return fmt.Errorf("failed to build docker image: %w", err)
		}

		// 3. Image Distribution
		if pushImage && registry != "" {
			fmt.Printf("📤 Pushing image to registry...\n")
			if err := docker.Push(imageWithTag); err != nil {
				return fmt.Errorf("failed to push image: %w", err)
			}
		} else if k3dCluster != "" {
			fmt.Printf("📥 Importing image into k3d cluster '%s'...\n", k3dCluster)
			if err := docker.K3dImport(imageWithTag, k3dCluster); err != nil {
				return fmt.Errorf("failed to import image to k3d: %w", err)
			}
		}

		// 4. Helm Deployment
		fmt.Printf("⛵ Deploying with Helm to namespace %s...\n", namespace)
		chPath := chartPath
		if chPath == "" {
			// Try to use a default or packaged chart path
			chPath = "./charts/app"
		}
		
		chPath, _ = filepath.Abs(chPath)

		if err := k8s.HelmUpgradeInstall(appName, chPath, namespace, imageRef, tag, dryRun); err != nil {
			return fmt.Errorf("helm deployment failed: %w", err)
		}

		if dryRun {
			fmt.Println("✅ Dry run completed successfully.")
			return nil
		}

		// 5. Validation
		fmt.Printf("⏳ Waiting for rollout to complete...\n")
		if err := k8s.WaitForRollout(appName, namespace); err != nil {
			return fmt.Errorf("deployment rollout failed: %w", err)
		}

		fmt.Println("✅ Deployment completed successfully!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deployCmd)
	deployCmd.Flags().StringVarP(&appName, "app", "a", "myapp", "Name of the application")
	deployCmd.Flags().StringVarP(&registry, "registry", "r", "", "Docker registry (e.g. localhost:5000)")
	deployCmd.Flags().StringVar(&k3dCluster, "k3d-cluster", "k3s-default", "k3d cluster name to import image into")
	deployCmd.Flags().BoolVar(&pushImage, "push", false, "Push image to registry instead of using k3d import")
	deployCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Run helm in dry-run mode")
	deployCmd.Flags().StringVar(&chartPath, "chart", "", "Path to custom helm chart (defaults to ./charts/app)")
}
