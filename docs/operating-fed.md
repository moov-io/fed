---
layout: page
title: Operating Fed
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Operating Fed

## Where the data comes from

When Fed starts, it picks the source for the FedACH list and for the Fedwire list. It checks the sources in this order and uses the first one that applies:

1. `INITIAL_DATA_DIRECTORY`. Fed uses the first file name from the [list of names](../usage-docker/#using-current-data-with-docker) that exists in the directory. If the directory does not exist or has none of the names, Fed goes to the next source.
2. A download from Federal Reserve eServices, when `FRB_ROUTING_NUMBER` and `FRB_DOWNLOAD_CODE` are set. (Setting `FRB_DOWNLOAD_URL_TEMPLATE` also starts a download.) If the download fails, Fed exits. It does not fall back to the files.
3. The files at `FEDACH_DATA_PATH` and `FEDWIRE_DATA_PATH`. The defaults are `./data/FedACHdir.txt` and `./data/fpddir.txt`, and the Docker images set them to `/data/fed/FedACHdir.txt` and `/data/fed/fpddir.txt`.

If only one of `FRB_ROUTING_NUMBER` and `FRB_DOWNLOAD_CODE` is set, Fed exits at startup with an error, even when `INITIAL_DATA_DIRECTORY` has the files. Set both values or neither.

The server logs the file it uses. A file is read one time, at startup. Fed has no reload: restart the process or container to load a changed file or to download the directory again.

## Health checks, version and metrics

The admin server listens on port `9096` and has these routes:

| Route | Description |
|-------|-------------|
| `GET /live` | Returns HTTP 200 with an empty body. |
| `GET /ready` | Returns HTTP 200 with an empty body. |
| `GET /version` | Returns the version of the server, for example `v0.16.4`. |
| `GET /metrics` | Prometheus metrics. |

`/live` and `/ready` do not check the HTTP server on port `8086`. They return HTTP 200 while the process runs, including while it still loads the data. To check that Fed can answer searches, use `GET /ping` on port `8086`. It returns `PONG` after the data is loaded and the HTTP server is listening.

The `moov/fed` image is built `FROM scratch`, so it has no shell and no `curl`. A Docker `HEALTHCHECK` that runs a command in the container cannot work, and the image does not set one. Use a check from outside the container, such as a Kubernetes `httpGet` probe (see [Kubernetes](../kubernetes/)) or a monitor that calls `/ping`.

## Admin port security

The admin port serves metrics and, by default, Go pprof profiling routes (`/debug/pprof/`). Do not publish port `9096` on a public network. In Docker, bind it to the loopback address (`-p 127.0.0.1:9096:9096`) or leave it unpublished and let your metrics system reach it on the container network. Turn off pprof with `HTTP_ADMIN_PPROF_ENABLED=false`. If you need pprof, set `HTTP_ADMIN_PPROF_ENABLED=true` and `HTTP_ADMIN_PPROF_SECRET`. The secret protects the pprof routes only when `HTTP_ADMIN_PPROF_ENABLED` is set. When the variable is unset, pprof is on and the secret is not used.

## Startup errors

Fed writes a startup error that stops the server (a bad data file, a failed download, a partial FRB setting) at `level=error` and exits with status 1. Fed also exits with status 1 when the HTTP server cannot listen, for example when the port is already in use.
