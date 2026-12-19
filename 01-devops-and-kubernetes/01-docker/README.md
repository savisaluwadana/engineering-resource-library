# Docker

A comprehensive theory-first handbook for understanding how Docker builds, isolates, networks, and operates applications. Start with the fundamentals, then inspect actual behavior in labs. The next module, Kubernetes, is intentionally separate.

## Learning path

| Chapter | What you should understand |
| --- | --- |
| [01. Container fundamentals](01-container-fundamentals.md) | Linux processes, namespaces, cgroups, runtime architecture, lifecycle |
| [02. Images, Dockerfiles and build optimization](02-images-and-builds.md) | OCI images, filesystems, layers, caches, multi-stage builds and measurable size reduction |
| [03. TCP/IP and networking foundations](03-tcp-ip.md) | TCP/UDP, sockets, DNS, subnets, routing, NAT, HTTP/TLS |
| [04. Docker networking internals](04-docker-networking.md) | Linux bridges, veth, packet paths, driver selection, published ports |
| [05. YAML and Docker Compose](05-compose.md) | Compose models, service discovery, reverse proxies, multi-network isolation, volumes |
| [06. Storage, operations and security](06-operations.md) | Persistent state, signals, debugging, resources, secrets, supply-chain controls |
| [07. Hands-on labs and interview review](07-labs.md) | Experiments and explanations with expected outcomes |

## Labs

- [Basic Go service](labs/01-basic/): image build, port publishing and Compose.
- [Image size and cache comparison](labs/02-image-optimization/README.md): compare builder-heavy and minimal images.
- [Multi-tier Compose lab](labs/03-compose-networking/README.md): Nginx → Go API → Redis, isolated networks and named volume.

## Environment

Use Docker Engine on a disposable Linux VM for kernel-level experiments, or Docker Desktop for normal labs. Docker Compose v2 is needed for Compose steps. The Linux network namespace, bridge and firewall commands are Linux VM/host commands; on macOS and Windows the Linux Docker engine typically runs in a VM, so inspect its behavior with container-level commands rather than expecting Linux interfaces on the desktop host.

All examples are educational and use local loopback port bindings by default. The image tags are illustrative version families, not immutable production pins. Expected lab results are specified but real timing and sizes depend on platform and build state. Do not run cleanup or resource-intensive experiments against an important Docker daemon.

## Completion criteria

Explain how a request reaches a process in a container; predict how a Dockerfile change affects the cache; prove that service names resolve and network isolation works; demonstrate that a named volume outlives a container; troubleshoot a failed request without guessing.

Continue with [Kubernetes](../02-kubernetes/README.md) after completing the Docker labs.
