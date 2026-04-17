package k8s

import (
	"fmt"
	"os"
	"os/exec"
)

// HelmUpgradeInstall runs helm upgrade --install with the given values.
func HelmUpgradeInstall(appName, chartPath, namespace, imageRef, tag string, dryRun bool) error {
	args := []string{
		"upgrade", "--install", appName, chartPath,
		"--namespace", namespace,
		"--create-namespace",
		"--set", fmt.Sprintf("image.repository=%s", imageRef),
		"--set", fmt.Sprintf("image.tag=%s", tag),
		"--set", fmt.Sprintf("nameOverride=%s", appName),
		"--wait", // Wait for resources to be ready
	}

	if dryRun {
		args = append(args, "--dry-run")
	}

	cmd := exec.Command("helm", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// HelmRollback rolls back a release to a previous revision.
func HelmRollback(appName, namespace string) error {
	cmd := exec.Command("helm", "rollback", appName, "--namespace", namespace)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// HelmStatus gets the status of a helm release.
func HelmStatus(appName, namespace string) error {
	cmd := exec.Command("helm", "status", appName, "--namespace", namespace)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
