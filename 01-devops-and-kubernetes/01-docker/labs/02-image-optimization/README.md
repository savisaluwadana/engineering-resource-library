# Lab: image size and caching

Use the same source for two builds, so the comparison measures packaging rather than functionality. Run from this directory.

```sh
docker build --progress=plain -f Dockerfile.large -t docker-lab:large ../01-basic
docker build --progress=plain -f ../01-basic/Dockerfile -t docker-lab:small ../01-basic
docker image inspect docker-lab:large docker-lab:small --format '{{join .RepoTags ","}} {{.Size}} bytes'
docker image history docker-lab:large
docker image history docker-lab:small
```

In Docker, -f paths are interpreted relative to current shell directory in local builds. The context is ../01-basic in both commands. Compare the same target architecture and exact source.

Expected: the large image retains the base Go SDK and source/build artifacts; the small one contains the static binary. Values vary by architecture and versions, so record actual outputs.

Calculate reduction as 100 × (large_bytes − small_bytes) / large_bytes. Distinguish inspect size from registry compressed transfer and unique local storage.

Build the small image again using --progress=plain and inspect cached steps; modify the greeting in main.go and rerun. Restore the original code afterward. Compare only equivalent warm/cold build conditions.

Clean up:
```sh
docker image rm docker-lab:large docker-lab:small
```
