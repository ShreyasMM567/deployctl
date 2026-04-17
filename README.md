# deployctl

`deployctl` is a production-quality CLI tool built with Go that automates the process of deploying an application from a `.tar` archive into a local Kubernetes cluster (like k3d). It orchestrates container build, image distribution, and Kubernetes deployment using Docker and Helm.

## Prerequisites

- `go` (1.21+)
- `docker`
- `k3d`
- `kubectl`
- `helm`

## Installation

Build the binary using the provided Makefile:

```sh
make build
```

This will produce the `deployctl` binary in the current directory.

## Usage

### 1. Deploy an Application

To deploy an application from a `.tar` archive (which must contain a `Dockerfile`):

```sh
./deployctl deploy path/to/app.tar --app myapp --k3d-cluster k3s-default
```

What it does:
1. Extracts the archive into a temporary directory.
2. Builds a Docker image using the extracted `Dockerfile`.
3. Imports the image directly into your k3d cluster (or pushes to a registry if `--push` and `--registry` are used).
4. Deploys the application via Helm using the generic chart in `./charts/app`.
5. Waits for the deployment rollout to complete.

### 2. Check Status

Show the status of the Helm release, pods, and services:

```sh
./deployctl status myapp
```

### 3. Stream Logs

Stream logs from all containers in the application's pods:

```sh
./deployctl logs myapp
```

### 4. Rollback

If you need to instantly rollback to the previous Helm release:

```sh
./deployctl rollback myapp
```

## Architecture

- **cmd/**: CLI interface defined using Cobra.
- **internal/docker/**: Logic for building images and communicating with Docker/k3d.
- **internal/k8s/**: Logic to execute Helm charts and Kubectl commands.
- **pkg/utils/**: Helper utilities for un-tarring archives and command execution.
- **charts/app/**: Generic, highly versatile Helm chart used for dynamically deploying the apps.
