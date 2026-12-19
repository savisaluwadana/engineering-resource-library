# 01 — Container fundamentals

## Why containers?

A service has source code, runtime libraries, configuration and runtime state. Copying source alone does not reconstruct the environment. An image packages the executable and its filesystem dependencies; a container launches an isolated process from that image. Configuration and persistent data are supplied separately. This improves repeatability, but does not remove kernel, architecture or external-service dependencies.

| VM | Linux container |
| --- | --- |
| Guest kernel and virtual hardware | Processes sharing the Docker host's Linux kernel |
| Hypervisor boundary | OS isolation mechanisms |
| Usually boots an operating system | Usually starts the configured application process |
| Useful for separate OS/kernel needs | Useful for dense, repeatable application workloads |

Container isolation is not equivalent to a separate virtual machine. On Desktop, the Linux host is usually a VM.

## Linux mechanisms

- **PID namespace:** gives processes a scoped process tree; PID 1 inside the namespace has special signal and child-reaping responsibilities.
- **Mount namespace:** provides a distinct filesystem view, including image root and mounted volumes.
- **Network namespace:** provides a distinct set of interfaces, routes, sockets and loopback.
- **UTS namespace:** isolates hostname and domain name.
- **IPC namespace:** isolates certain interprocess communication objects.
- **User namespace:** can map container user IDs to different host IDs; use depends on configuration.
- **Cgroups:** account for and control CPU, memory and other resources; namespaces isolate views, cgroups manage resource use.
- **Capabilities, seccomp and LSMs:** constrain privileges/system calls and enforce policies. They complement rather than replace each other.

Kernel features are platform-dependent; Docker Desktop runs Linux containers inside its Linux environment.

## Docker architecture

```mermaid
flowchart LR
  CLI[Docker CLI / Compose] -->|Engine API| D[dockerd]
  D --> B[BuildKit builder]
  B --> I[Image store / registry]
  D --> C[containerd]
  C --> R[OCI runtime e.g. runc]
  R --> P[Linux process]
  P --- K[Namespaces / cgroups / mounts]
```

The CLI is a client: it is not the container runtime. It calls the daemon, often through a Unix socket on Linux. The daemon coordinates image, container, storage and network operations. BuildKit evaluates build steps; containerd manages runtime lifecycle; a low-level OCI runtime sets up the process isolation. Exact image-store and runtime internals depend on engine configuration.

## What happens when Docker runs an image?

For `docker run -d --name web -p 127.0.0.1:8080:8080 engineering-library-demo:local`:

1. CLI parses options and sends an API request to the selected daemon.
2. The daemon finds the image locally or pulls it according to pull policy.
3. Image metadata provides the default command, entrypoint, environment and working directory.
4. A new container is created with a writable filesystem view over image layers; requested mounts are attached.
5. The engine configures networking, interfaces, addresses and the port mapping.
6. The runtime creates namespaces, cgroups and the application process.
7. Detach returns control to the CLI while the process keeps running.
8. When the main process exits, the container stops. A configured restart policy may launch it again.

A container is not inherently a server: `docker run --rm alpine:3.22 echo hello` runs one short command and exits. `docker exec` starts an additional process in a running container, not a new container.

## Lifecycle commands

| Command | Meaning |
| --- | --- |
| `docker create` | Define a container but do not start it |
| `docker start` | Start an existing stopped container |
| `docker run` | Create and start a new container |
| `docker ps -a` | List running and stopped containers |
| `docker logs` | Read collected stdout/stderr |
| `docker exec` | Start another process inside a running container |
| `docker stop` | Request graceful termination, then force kill after timeout |
| `docker rm` | Remove a stopped container; not the image |
| `docker image rm` | Remove an image reference/image when possible |

## Inspect the isolation

```sh
docker run -d --name namespace-lab alpine:3.22 sleep 300
docker exec namespace-lab ps
docker exec namespace-lab cat /proc/1/status
docker exec namespace-lab ip addr
docker inspect namespace-lab --format '{{.State.Pid}}'
docker rm -f namespace-lab
```

Inside, `sleep` is normally PID 1; on a native Linux host the inspect result is its host PID. On Desktop this PID belongs to the Linux VM. Do not use host privileges just to make inspection easier.

## References

- [Docker overview](https://docs.docker.com/get-started/docker-overview/)
- [Runtime specification](https://github.com/opencontainers/runtime-spec)
- [Docker security](https://docs.docker.com/engine/security/)
