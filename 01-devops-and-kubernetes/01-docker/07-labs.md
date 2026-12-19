# 07 — Hands-on labs and interview review

Run commands in the referenced lab directory unless specified. Use a disposable daemon or isolated test project. These are expected outcomes, not benchmark measurements.

## Lab 1 — Build and run a service

```sh
cd labs/01-basic
docker build -t engineering-library-demo:local .
docker run -d --name docker-basic -p 127.0.0.1:8080:8080 engineering-library-demo:local
curl http://127.0.0.1:8080/
curl http://127.0.0.1:8080/healthz
docker inspect docker-basic
docker logs docker-basic
docker rm -f docker-basic
docker compose up -d --build
curl http://127.0.0.1:8080/
docker compose down
```

Expected: greeting and ok; inspecting the container reveals image reference, command, port binding and network. Explain why curl from the host hits the published port, whereas another container on the app network would use app:8080.

## Lab 2 — Quantify image size and cache

Follow the [optimization lab](labs/02-image-optimization/README.md). Explain why a runtime image never needs the Go compiler for this service. Modify a source line and compare build cache outcomes. Record cold vs warm builds separately.

## Lab 3 — Multi-tier Compose

Follow the [networking lab](labs/03-compose-networking/README.md). Prove that the proxy can reach API but cannot resolve cache on its own network. Trace every socket from the host client to Redis. Recreate a cache container without deleting its volume; confirm the counter persists.

## Challenge cases

| Failure | Experiment | Expected lesson |
| --- | --- | --- |
| Port conflict | Run a second local app on the already published port | Only one ordinary listener can bind a particular address/port/protocol |
| Wrong hostname | Try localhost:8080 from unrelated debug container | Loopback is namespace-local |
| DNS isolation | Run lookup from frontend network for cache | Name discovery depends on shared network membership |
| Dependency unavailable | Stop cache, POST /hits | API deadline and 503 response distinguish dependency failure |
| Cache invalidation | Change a source file then rebuild | Affected steps rebuild, unchanged inputs may reuse records |
| Resource limit | Observe docker stats during requests | Concurrency, memory and CPU affect latency; use bounded experiments |

## Interview questions and target answers

1. Image vs container? Image is immutable packaged artifact; container is an instance with runtime state and writable filesystem.
2. Why not a VM? Linux processes share a kernel, unlike ordinary guest-OS VMs.
3. Namespace vs cgroup? Scoped views versus resource accounting/limits.
4. ENTRYPOINT vs CMD? Executable versus default command/arguments depending on how configured; runtime overrides differ.
5. COPY vs RUN? Input files versus build-time execution; neither starts the final app.
6. Why multistage? Exclude build-time dependencies from runtime.
7. EXPOSE vs publish? Metadata vs host address/port mapping.
8. Why 0.0.0.0 instead of localhost? Wildcard bind accepts requests arriving on the container interface.
9. How do Compose services find peers? Shared user-defined network, service names, embedded DNS.
10. What are veth, bridge and NAT? Virtual links, L2 forwarding, and address/port translation.
11. Does depends_on guarantee availability? Initial ordering/optional health gating, not runtime health.
12. Container crashes: what first? State, exit/OOM, logs, configuration, then network/resources.
13. Why not use mutable container IPs? Recreation changes addresses; use DNS/discovery and reconnect behavior.
14. How does a volume differ from an image? Managed mutable data independent of image and normal container recreation.
15. Is a small image inherently secure? No: dependencies, runtime privileges, isolation and update practice matter.

## Exit checklist

- Draw the packet path through a published port and reverse proxy.
- Explain TCP handshake, DNS, NAT, loopback and container service discovery.
- Compare images using locally measured bytes and explain why caching affects rebuild time.
- Design a least-exposed Compose topology, document deliberate port mappings and prove connectivity.
- Diagnose a stopped dependency without removing all containers or data.
