# Lab: proxy → API → Redis

The proxy alone publishes a host port. The Go API joins frontend and backend; Redis joins the internal backend only. The Redis volume stores the append-only log. This toy app sends one basic Redis RESP INCR command per POST /hits request without a client package to make the protocol path visible; a production service should use a maintained Redis client, pooling, authentication, encryption where required, and robust telemetry.

## Run

```sh
docker compose config
docker compose up -d --build
docker compose ps
curl -i http://127.0.0.1:8080/
curl -i -X POST http://127.0.0.1:8080/hits
curl -i -X POST http://127.0.0.1:8080/hits
docker compose logs
```

Expected: root greeting; successive integer counter results increase by one. API /healthz reports process readiness only. Startup gates on Redis ping, but /hits still handles subsequent network failures.

## Inspect network isolation

```sh
docker network inspect docker-networking-lab_frontend
docker network inspect docker-networking-lab_backend
docker run --rm --network docker-networking-lab_frontend alpine:3.22 wget -qO- http://api:8080/
docker run --rm --network docker-networking-lab_frontend alpine:3.22 nslookup cache
docker compose exec cache redis-cli GET hits
```

Expected: frontend lookup of cache fails; API request succeeds; Redis reports the counter. The temporary alpine image must already be available locally if pulling images is restricted. Docker's DNS isolation is not authentication. Host daemon administrators can still manage the cache.

Stop cache and call /hits: expect HTTP 503 when the connection fails or response times out. Start cache and call /hits again. The counter persists across restart with its data volume.

```sh
docker compose stop cache
curl -i -X POST http://127.0.0.1:8080/hits
docker compose start cache
curl -i -X POST http://127.0.0.1:8080/hits
```

Redis may need a moment to become healthy after restart. Check compose ps and send a new deliberate POST as appropriate. Avoid automatically retrying an ambiguous increment in production because it may already have executed.

Recreating API can change its address. Nginx here resolves the upstream at config load; reload it with docker compose exec proxy nginx -s reload after recreating API, or design dynamic DNS resolution in a production proxy.

## Cleanup

Normal cleanup keeps named volumes:
```sh
docker compose down
```

To deliberately erase the demonstration counter as well, use docker compose down -v while the lab definition is present. This deletes the lab volume.
