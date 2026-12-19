# From Application to Docker to Kubernetes

> Status: Starter lab

## Goal

Follow a small Go HTTP service from source code to a container image, then run it locally with Docker Compose and in a local Kubernetes cluster.

## Architecture

```mermaid
flowchart LR
  A[Go source] --> B[Docker build: compile]
  B --> C[Runtime image]
  C --> D[Docker Compose container]
  C --> E[Kubernetes Deployment]
  E --> F[Pods]
  G[Client] --> H[Service]
  H --> F
```

## Prerequisites

- Docker with Compose v2.
- Go 1.25 for running without Docker (optional).
- kind and kubectl for the Kubernetes portion.

## 1. Run the app

```sh
go run .
# In another terminal:
curl http://localhost:8080/
curl http://localhost:8080/healthz
```

The root endpoint returns `hello from engineering-resource-library`; the health endpoint returns `ok`. Stop the local server before starting Compose.

## 2. Build a container image

```sh
docker build -t engineering-library-demo:local .
docker image ls engineering-library-demo
docker compose up -d
curl http://localhost:8080/
docker compose down
```

A multi-stage build compiles the binary in a Go builder image and copies only the executable into a minimal runtime image. The build instructions are cached when their inputs do not change; modifying source invalidates the relevant COPY and build steps. The final image runs as a numeric non-root user.

Compose maps host port 8080 to the application's container port. A separate Compose network would allow additional services to communicate by service name, rather than by hard-coded IP address.

## 3. Run in Kubernetes

```sh
kind create cluster --name engineering-library
kind load docker-image engineering-library-demo:local --name engineering-library
kubectl --context kind-engineering-library apply -f k8s.yaml
kubectl --context kind-engineering-library rollout status deployment/engineering-demo
kubectl --context kind-engineering-library get pods,svc
kubectl --context kind-engineering-library port-forward service/engineering-demo 8080:80
```

In another terminal, run `curl http://localhost:8080/`. Stop the port-forward with Ctrl+C when finished.

A Deployment maintains the desired number of application replicas. The Service selects matching Pods and provides an internal stable endpoint. Readiness determines whether the Service should route traffic to a Pod, and liveness detects a failed running process.

## Challenges

- Change the response, rebuild the image, and examine which build steps were cached.
- Scale the Deployment to three replicas and inspect the Pods.
- Delete a Pod and observe replacement by its controller.
- Explain why a production deployment should use an immutable image digest rather than a mutable tag.

## Troubleshooting and trade-offs

- Port already in use: stop the local process or change the host-side port.
- ImagePullBackOff: confirm the image tag was loaded into the selected kind cluster.
- Unready Pods: inspect events and logs using `kubectl describe pod` and `kubectl logs`.
- This single-service lab intentionally omits external databases, TLS, ingress, distributed tracing, registry publishing, and production security policies. Production systems require additional controls and testing.

## Cleanup

```sh
docker compose down
kind delete cluster --name engineering-library
```

## References

- [Docker build documentation](https://docs.docker.com/build/)
- [Docker Compose documentation](https://docs.docker.com/compose/)
- [Kubernetes Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)
- [Kubernetes Services](https://kubernetes.io/docs/concepts/services-networking/service/)
- [kind documentation](https://kind.sigs.k8s.io/)
