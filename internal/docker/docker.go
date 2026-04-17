package docker

import (
	"os"
	"os/exec"
)

func Build(contextDir, tag string) error {
	cmd := exec.Command("docker", "build", "-t", tag, ".")
	cmd.Dir = contextDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func Push(imageWithTag string) error {
	cmd := exec.Command("docker", "push", imageWithTag)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func K3dImport(imageWithTag, clusterName string) error {
	cmd := exec.Command("k3d", "image", "import", imageWithTag, "-c", clusterName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
