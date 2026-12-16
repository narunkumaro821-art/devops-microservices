# DevOps Microservices Platform

A containerized Go microservices application deployed on a local Kubernetes cluster using Docker, Kind, Helm, and GitHub Actions. The project demonstrates HTTPS communication, automated deployments, monitoring, centralized logging, and Kubernetes security practices.

## 1. Architecture

```text
                    Client
                      |
                 HTTPS :8417
                      |
                Reverse Service
                      |
               Reverse Deployment
                  (2 replicas)
                      |
             HTTPS service request
                      |
             Hello ClusterIP Service
                      |
                Hello Deployment
                  (2 replicas)
                      |
                 JSON Response

Monitoring:
Prometheus + Grafana

Logging:
Grafana Alloy -> Loki -> Grafana

Deployment:
GitHub Actions -> GHCR -> Kind -> Helm
```

## 2. Technology Stack

| Area | Tools |
|---|---|
| Application | Go |
| Containers | Docker |
| Orchestration | Kubernetes, Kind |
| Package management | Helm |
| TLS certificates | cert-manager |
| CI/CD | GitHub Actions |
| Image registry | GitHub Container Registry, local Docker registry |
| Metrics | Prometheus |
| Dashboards and alerts | Grafana |
| Logging | Loki, Grafana Alloy |
| Infrastructure as Code | Terraform (optional local exercise) |

## 3. Application Services

### Hello Service
- Listens on HTTPS port 8443.
- Returns JSON containing an ID and message.
- Supports a custom message using a query parameter.

### Reverse Service
- Listens on HTTPS port 8417.
- Calls Hello using Kubernetes service DNS.
- Validates the upstream TLS certificate.
- Reverses the response message and converts it to uppercase.
- Returns the original ID.
- Adds the `X-Mirror-Id: k7` response header.

Example:

Request:

`https://localhost:8418/?message=Kubernetes`

Response:

```json
{
  "id": "1",
  "message": "SETENREBUK"
}
```

## 4. Docker

Both services use multi-stage Docker builds.

Benefits:
- Smaller runtime images.
- Reduced attack surface.
- No Go compiler in the final runtime image.
- Non-root container execution.

## 5. Kubernetes Deployment

The application is deployed to a local Kind cluster.

Namespace: `microservices`

Deployments:
- hello: 2 replicas
- reverse: 2 replicas

Services:
- hello: ClusterIP, HTTPS port 443
- reverse: ClusterIP, HTTPS port 443

Additional configurations:
- Startup, readiness and liveness probes.
- CPU and memory requests and limits.
- PodDisruptionBudgets.
- NetworkPolicy resources.
- Graceful shutdown handling.
- Non-root containers and read-only root filesystems.

## 6. TLS and Certificate Management

cert-manager manages application certificates using a development CA issuer.

- Hello uses its own TLS certificate.
- Reverse uses its own TLS certificate.
- Reverse trusts the development CA when connecting to Hello.
- Internal communication uses HTTPS.

## 7. CI/CD Pipeline

GitHub Actions automates:

1. Go tests and static checks.
2. Docker image builds.
3. Helm lint and template validation.
4. Container image publishing to GHCR.
5. Helm deployment to the local Kind cluster through a self-hosted runner.
6. Kubernetes rollout verification.

The deployment workflow uses commit-specific image tags.

Repository: https://github.com/narunkumaro821-art/devops-microservices

## 8. Monitoring

Prometheus collects Kubernetes and infrastructure metrics.

Grafana provides dashboards for:
- Node CPU usage.
- Node memory usage.
- Microservices pod count.
- Running microservices pods.
- Kubernetes node health.
- Available Deployment replicas.

Grafana alert rules monitor replica availability and unhealthy pod states.

## 9. Centralized Logging

Logging pipeline:

`Kubernetes Pods -> Grafana Alloy -> Loki -> Grafana Explore`

Grafana Alloy discovers Kubernetes pods and collects container logs.

Loki stores logs, which can be queried in Grafana Explore using LogQL.

Example query:

```logql
{namespace="microservices"}
```

## 10. Security Practices

- Non-root containers.
- Read-only root filesystem.
- All Linux capabilities dropped.
- Privilege escalation disabled.
- RuntimeDefault seccomp profile.
- Service-account token automount disabled.
- HTTPS communication between services.
- TLS certificate verification for upstream requests.
- Kubernetes resource requests and limits.

## 11. Validation and Testing

The following checks were performed during the project:

- Go unit tests using `go test ./...`.
- Docker multi-stage image builds.
- Local registry image publishing and image pulls from Kind nodes.
- Helm deployment and rollout verification.
- HTTPS API request validation.
- Kubernetes pod self-healing after pod deletion.
- Reverse service availability after Hello pod replacement.
- Prometheus target verification.
- Grafana dashboard and alert configuration.
- Loki and Alloy log ingestion and query validation.
- GitHub Actions CI/CD execution.

## 12. Useful Commands

Check application pods:

```powershell
kubectl get pods -n microservices
```

Check deployments:

```powershell
kubectl get deployments -n microservices
```

Check services:

```powershell
kubectl get services -n microservices
```

Check certificates:

```powershell
kubectl get certificates -n microservices
```

Check monitoring pods:

```powershell
kubectl get pods -n monitoring
```

Check Helm releases:

```powershell
helm list -A
```

Run Go tests:

```powershell
go test ./...
```

## 13. Lab Limitations

- The environment uses local Kind rather than a production cloud Kubernetes cluster.
- NetworkPolicy resources exist, but enforcement depends on a policy-aware CNI.
- Metrics Server uses a lab-only kubelet TLS workaround.
- Loki uses temporary filesystem storage; logs are not persistent across pod recreation.
- Email alert delivery requires SMTP configuration.
- The local development CA is not intended for production use.

## 14. Learning Outcomes

This project demonstrates practical experience with:

- Microservices development.
- Docker containerization and image optimization.
- Kubernetes deployments and services.
- Helm-based application deployment.
- TLS and certificate management.
- CI/CD automation.
- Infrastructure and application monitoring.
- Centralized log collection and analysis.
- Kubernetes security and troubleshooting.

