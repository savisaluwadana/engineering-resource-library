# 06 — Storage, operations and security

## Where state lives

A container writable filesystem is tied to the container lifecycle. Stopping and restarting it preserves the layer, but removing/recreating it typically loses files in that layer. Store durable data outside it.

| Type | Ownership | Typical use |
| --- | --- | --- |
| Named volume | Docker-managed | Database and service state |
| Bind mount | Explicit host path | Development source/config |
| tmpfs | In-memory ephemeral mount on Linux | Temporary sensitive/nonpersistent data |
| Image layer | Immutable artifact | Application and packaged dependencies |

A bind mount hides existing content at its mount target while mounted. A named volume is not automatically a backup; it can be deleted or lost with the host. Permissions follow the effective container UID/GID and runtime context. Do not copy a database's live data folder as a naive backup; use database-aware consistent backup/restore procedures.

Exercise:

```sh
docker volume create docker-handbook-data
docker run --rm -v docker-handbook-data:/data alpine:3.22 sh -c 'echo hello >/data/demo.txt'
docker run --rm -v docker-handbook-data:/data alpine:3.22 cat /data/demo.txt
docker volume rm docker-handbook-data
```

## Resources and lifecycle

Containers share host resources unless constrained. Memory limits may cause OOM termination; CPU quotas throttle CPU and do not reserve dedicated CPU cores. Inspect current usage with docker stats and metadata with docker inspect. Use measured workload patterns to set limits and watch host disk usage (image layers, volume data and logs).

```sh
docker run --rm --memory=128m --cpus=0.5 alpine:3.22 echo constrained
docker system df
docker image ls
```

Applications should handle SIGTERM and allow graceful shutdown. Use an init wrapper where needed to reap children. Docker stop eventually forces termination after the timeout. A healthcheck can mark a container unhealthy but ordinary Docker restart policies respond to process exit, not health state alone. Monitor readiness separately from liveness.

## Debugging decision tree

1. Configuration: docker compose config, check correct daemon/context, correct tags, environment and mounted files.
2. Lifecycle: docker compose ps -a, docker logs, docker inspect state (exit code, OOMKilled, health).
3. Listening socket: does the app listen on the expected container address/port? A scratch image lacks shell/tools; use a separate disposable debug container sharing the appropriate network or instrument the app.
4. DNS: inspect network membership and resolve service name from a peer on that network.
5. TCP: test destination container port; refused often means no listener/rejection; timeout may indicate filtering or an unreachable endpoint.
6. HTTP: curl -v, check proxy logs, path, upstream protocol and timeouts. 502/504 often point to upstream connection/response failures.
7. Resource pressure: inspect stats, logs, disk use, host performance and quotas.

## Production security and reliability

- Run as non-root, avoid privileged mode, do not mount the Docker socket into ordinary apps (daemon access is highly privileged).
- Drop unnecessary capabilities, enable no-new-privileges where appropriate, use read-only root filesystem and specific writable mounts as needed.
- Publish only required ports, use network separation, application authentication/TLS and tenant-aware authorization; a shared bridge is not a tenant policy engine.
- Prefer secret management and file mounts over baked-in secrets. Compose local secrets are files, not a full external vault or automatic encryption at rest.
- Lock dependencies, use trusted base images, pin and regularly update versions/digests, scan artifacts, preserve provenance, sign releases if required.
- Use structured stdout/stderr and log rotation, metrics, tracing, health checks, alerting and rollback plans.
- For state use backups, periodic restore tests, correct permissions and durability requirements. One host is a single failure domain.
- Be cautious with docker system prune and volume deletion; operate on known lab objects rather than broadly deleting daemon resources.

## References

- [Volumes](https://docs.docker.com/engine/storage/volumes/)
- [Bind mounts](https://docs.docker.com/engine/storage/bind-mounts/)
- [Resource constraints](https://docs.docker.com/engine/containers/resource_constraints/)
- [Docker security](https://docs.docker.com/engine/security/)
- [Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/)
