# KubeLintor

**Find configuration risks before they reach your cluster.**

KubeLintor is an offline Kubernetes configuration security scanner written in Go.

It statically analyzes Kubernetes YAML and JSON manifests to identify potentially dangerous configurations, security misconfigurations and operational issues.

Unlike cluster-dependent security tools, KubeLintor is designed to work directly against local Kubernetes manifests without requiring a running cluster or kubeconfig.

## Planned Features

- Privileged container detection
- Root execution detection
- Dangerous hostPath mount detection
- Missing resource requests and limits
- Missing readiness probes
- Security context analysis
- Linux capability analysis
- RBAC permission analysis
- JSON and SARIF reporting
- CI/CD integration

## Installation

Binary releases will be available through GitHub Releases.

## Usage

```bash
kubelintor scan ./k8s/
```

Scan recursively:

```bash
kubelintor scan ./k8s/ --recursive
```

Generate JSON reports:

```bash
kubelintor scan ./k8s/ --format json
```

## Architecture

KubeLintor uses a static analysis pipeline:

Manifest Discovery → Parsing → Resource Normalization → Security Analysis → Reporting

## Development

Requirements:

- Go
- Git

Run tests:

```bash
go test ./...
```

Build:

```bash
make build
```

## Project Status

Early development. The initial CLI and manifest discovery components are being developed.

## License

Apache License 2.0