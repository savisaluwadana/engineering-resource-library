# 05 — YAML and Docker Compose

Compose defines a multi-container application declaratively. It is not a distributed scheduler or a substitute for Kubernetes. It can create containers, networks, volumes, mount configuration, and reconcile changes on one Docker daemon.

## YAML basics

YAML represents mappings (key: value), sequences (items prefixed by hyphens), strings, numbers, booleans, and null. Indentation is significant; use spaces and consistent levels. Quote values that look like booleans or contain special syntax when they must be strings. Compose implements a specific schema on top of YAML: valid YAML is not necessarily valid Compose.

```yaml
services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    environment:
      APP_PORT: "8080"
    ports:
      - "127.0.0.1:8080:8080"
    networks:
      - frontend
networks:
  frontend:
    driver: bridge
```

A mapping holds named fields. A sequence lists port strings. Compose supports interpolation with ${VARIABLE} and default patterns; `$$` escapes a literal dollar for container-side expansion. The .env file can supply Compose interpolation values; it is not automatically equivalent to injecting all variables into every container. Environment variables are not an ideal production secret store.

## Important fields

| Field | What it does |
| --- | --- |
| services | Named service definitions |
| image / build | Pull/select an image or build one from a context |
| command / entrypoint | Override defaults from image metadata |
| environment / env_file | Configure process environment |
| ports / expose | Publish host ports / declare container-facing ports |
| networks | Attach a service to named networks |
| volumes | Persist state or mount host/config files |
| depends_on | Control dependency ordering; service_healthy condition waits for checks |
| healthcheck | Observe service readiness/health in a configured command |
| restart | Runtime restart policy; not a healthcheck restart trigger |
| secrets | Grant selected services files from defined secret sources |

Use `docker compose config` to inspect the rendered configuration. Avoid sharing its output if it contains interpolated sensitive values.

## Default networking

By default Compose creates a project-scoped bridge (typically PROJECT_default), connects services to it, and makes services discoverable by their names. Container IPs can change on recreation; clients should reconnect and resolve service names rather than hold an IP forever. The port in service-to-service URLs is the container listening port, not the published host port.

In a service called api, localhost means api itself, never the separate db service. Use db:5432 when both share a network. The host may use localhost only when a port is published.

## Multi-tier scenario

```mermaid
flowchart LR
  U[Host client :8080] --> P[Proxy :80]
  subgraph frontend[Frontend user-defined bridge]
    P --> A[API :8080]
  end
  subgraph backend[Internal backend bridge]
    A --> C[Redis :6379]
  end
  C --> V[(Named volume)]
```

The proxy joins frontend only; cache joins backend only; API attaches to both networks. Only the proxy publishes a loopback port. Redis is not exposed to the host with a port publication; the internal backend lacks ordinary external connectivity. This is isolation at network membership level, not a fine-grained application authorization policy. An authorized daemon administrator can still reach/manage containers, and a compromised dual-homed API could relay traffic.

Request path: curl -X POST host:8080/hits → published proxy port → Nginx creates a separate TCP connection to api:8080 → API resolves cache and sends a Redis INCR command over a separate TCP connection → response returns through API and proxy. The network names in commands can be found via docker network ls.

## Startup and runtime behavior

Compose starts dependencies in order. A running process is not necessarily ready. `depends_on: condition: service_healthy` gates initial startup on a healthcheck, but it does not guarantee ongoing availability. Clients need timeouts, controlled retry/backoff where safe, and appropriate error behavior. Reverse proxies may cache DNS and must re-resolve upstream changes or be reloaded when upstream containers are recreated.

## Advanced cases

- Custom IPAM subnets: reserve non-overlapping ranges after checking LAN/VPN networks; static IPs rarely necessary for service discovery.
- External networks: explicitly create a shared network before attaching two independent Compose projects. Avoid ambiguous service names and unintended cross-project access.
- Multiple replicas: avoid fixed container_name and publishing the same fixed host port for every replica; place a proxy/load balancer in front and configure discovery appropriately.
- Internal networks: keep data services away from ordinary external egress, while a dual-network service still has its own reachable paths.
- Development vs production overrides: `docker compose -f compose.yaml -f compose.dev.yaml config` shows the merged result; ensure bind mounts and debug ports never unintentionally reach production.

## Commands

```sh
docker compose config
docker compose up -d --build
docker compose ps
docker compose logs -f
docker compose exec SERVICE COMMAND
docker compose stop
docker compose down
```

The named volume survives normal down unless removed explicitly. `docker compose down -v` deletes project volumes; use only with expendable lab data.

## References

- [Compose file reference](https://docs.docker.com/reference/compose-file/)
- [Compose networking](https://docs.docker.com/compose/how-tos/networking/)
- [Startup order](https://docs.docker.com/compose/how-tos/startup-order/)
- [YAML specification](https://yaml.org/spec/1.2.2/)
