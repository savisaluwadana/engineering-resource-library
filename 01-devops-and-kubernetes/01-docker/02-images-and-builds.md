# 02 — Images, Dockerfiles and build optimization

## Image vs container vs registry

An OCI-style image contains a configuration and filesystem layers referenced by digests. A manifest describes the configuration and layer blobs; a multi-platform index can reference manifests for different architectures. Tags are human-friendly mutable references; content digests identify exact artifacts. A registry distributes image blobs and manifests, whereas a container is an instance of an image plus its runtime configuration and writable state.

```mermaid
flowchart TB
  A[Container writable filesystem] --> B[Application files]
  B --> C[Dependencies]
  C --> D[Base filesystem]
  D --> E[Host Linux kernel - not part of image]
```

With common overlay-based storage, reading resolves the uppermost visible file, and updates may copy data into the writable layer. Deleting a file added in a prior immutable layer hides it in later layers; it usually does not remove the earlier layer's bytes. Some Docker installations use different snapshot/storage mechanisms.

## Dockerfile instructions

| Instruction | Role and common pitfall |
| --- | --- |
| FROM | Select the base for a stage; mutable tag can change |
| WORKDIR | Set/create working directory for subsequent operations |
| COPY | Copy from build context or stage; not arbitrary host paths |
| ADD | Additional source behavior such as local archive unpacking; use COPY when sufficient |
| RUN | Execute at build time, not container startup |
| ARG | Build argument; not a secret mechanism |
| ENV | Persist default environment in image configuration |
| USER | Select runtime user and following build commands' user |
| EXPOSE | Document expected container ports; no publishing by itself |
| ENTRYPOINT | Set default executable |
| CMD | Default command or arguments, can be overridden |
| HEALTHCHECK | Define an executable health test; binary must exist |
| LABEL | Add image metadata |
| STOPSIGNAL | Choose signal used for normal termination |

Prefer exec-form `ENTRYPOINT ["/app"]` so the app receives termination signals directly; shell-form behavior and shell expansion differ. An image may have history entries that only change metadata, not new filesystem blobs.

## How BuildKit builds

1. Docker parses the build request with its context (the final `.` in `docker build .`) and Dockerfile.
2. The builder resolves base images and evaluates the dependency graph for the selected target.
3. COPY inputs are filtered by .dockerignore. The builder checks relevant instruction inputs and reusable cache records.
4. RUN executes within the build environment; filesystem changes become stage snapshots.
5. Multi-stage builds can copy only artifacts needed by a later stage.
6. The exporter assembles image configuration and referenced layers and loads or publishes the result.

Build cache and resulting image size are different metrics. A large local cache can speed rebuilds even if the final runtime image is tiny. Independent BuildKit stages can be processed concurrently.

## Cache ordering example

For a project with external Go dependencies:

```dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /out/app .
FROM scratch
COPY --from=build /out/app /app
USER 65532:65532
ENTRYPOINT ["/app"]
```

This example assumes a committed go.sum (the standard-library-only lab has none). Dependency definitions change less frequently than source; ordering prevents needless dependency downloads. A cache mount is builder state, not a runtime layer. When using multiple cache-consuming RUN steps, mount the same directory in each relevant step.

For Node.js, the equivalent pattern is copying package.json and package-lock.json, running `npm ci`, then copying frequently edited source. In a final runtime stage install or copy only production dependencies; build artifacts may require additional runtime libraries.

## Image size: a concrete comparison

Run the [image optimization lab](labs/02-image-optimization/README.md). The builder-heavy image retains the Go SDK; the multi-stage image copies only a statically built executable. Measure the actual bytes instead of quoting a universal percentage.

| Technique | Effect | Caveat |
| --- | --- | --- |
| Multi-stage build | Excludes compiler and build dependencies | Copy all required runtime artifacts |
| Smaller compatible base | Less content to transfer | Alpine musl vs glibc compatibility; scratch lacks shell, CA certificates and timezone data |
| .dockerignore | Smaller build context and fewer unrelated invalidations | Do not exclude required inputs |
| Remove package indexes in same RUN | Avoid persisting temporary files in snapshots | Avoid cleanup in a later layer |
| Cache mounts | Faster rebuilds | Not necessarily smaller runtime image |
| Strip debug symbols | Smaller binary | Less debugging information |
| Reuse base layers | Can reduce incremental transfer/storage | Displayed image sizes may double-count shared layers |

A scratch image is appropriate for this self-contained static server. An HTTPS client may need CA trust roots; DNS resolution and timezone data should be considered. Do not equate small size with security: patch and scan runtime artifacts too.

## Production build policy

Pin deliberate versions/digests, rebuild for security updates, generate SBOM/provenance when supported, scan dependencies and image, publish immutable release tags, and verify the target platform (`linux/amd64`, `linux/arm64`). BuildKit build secrets should be mounted for the one step that needs them; never COPY tokens or pass sensitive material via ARG/ENV.

## References

- [BuildKit and context](https://docs.docker.com/build/concepts/context/)
- [Dockerfile reference](https://docs.docker.com/reference/dockerfile/)
- [Cache optimization](https://docs.docker.com/build/cache/optimize/)
- [Multi-stage builds](https://docs.docker.com/build/building/multi-stage/)
- [Best practices](https://docs.docker.com/build/building/best-practices/)
- [Build secrets](https://docs.docker.com/build/building/secrets/)
- [OCI image specification](https://github.com/opencontainers/image-spec)
