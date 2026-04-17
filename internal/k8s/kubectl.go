package k8s

import (
	"fmt"
	"os"
	"os/exec"
)

// WaitForRollout waits for the deployment to complete.
func WaitForRollout(appName, namespace string) error {
	cmd := exec.Command("kubectl", "rollout", "status", "deployment", appName, "--namespace", namespace)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Logs streaming logs from pods of a deployment.
func Logs(appName, namespace string) error {
	// Let's use label selector instead of deployment explicitly assuming standard labels
	selector := fmt.Sprintf("app.kubernetes.io/name=%s", appName)
	cmd := exec.Command("kubectl", "logs", "-f", "-l", selector, "--namespace", namespace, "--all-containers=true")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// GetStatus gets pods and services status.
func GetStatus(appName, namespace string) error {
	selector := fmt.Sprintf("app.kubernetes.io/name=%s", appName)
	cmd := exec.Command("kubectl", "get", "pods,svc", "-l", selector, "--namespace", namespace)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
