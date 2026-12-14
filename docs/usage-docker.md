---
layout: page
title: Docker
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Docker

We publish a [public Docker image `moov/fed`](https://hub.docker.com/r/moov/fed/) from Docker Hub or you can build the image from the repository. No configuration is required to serve on `:8086` and metrics at `:9096/metrics` in Prometheus format. We also have Docker images for [OpenShift](https://quay.io/repository/moov/fed?tab=tags) published as `quay.io/moov/fed`. Release tags (`<version>` and `latest`) are multi-arch indexes for `linux/amd64` and `linux/arm64`.

Moov Fed is dependent on Docker being properly installed and running on your machine. Ensure that Docker is running. If your Docker client has issues connecting to the service, review the [Docker getting started guide](https://docs.docker.com/get-started/).

```
docker ps
```
```
CONTAINER ID        IMAGE        COMMAND        CREATED        STATUS        PORTS        NAMES
```

Pull & start the Docker image:
```
docker pull moov/fed:latest
docker run -p 8086:8086 -p 9096:9096 moov/fed:latest
```

That image serves the bundled 2018 files. See [Using current data with Docker](#using-current-data-with-docker) to serve current data. For production, pin an image tag such as `moov/fed:v0.16.4` instead of `latest`.

## Build the image

To build the image from a checkout of the [repository](https://github.com/moov-io/fed), run `docker build`. Use `--build-arg VERSION` to set the version that the server reports. A build without it reports `dev`.

```
docker build -t fed --build-arg VERSION=v0.16.4 .
docker run -p 8086:8086 -p 9096:9096 fed
```

`Dockerfile-openshift` builds the image that we publish as `quay.io/moov/fed`.

## Test a running server

The `moov/fedtest` image checks that a running Fed server answers a search. It calls the ACH and Wire search routes and prints `[SUCCESS]` for each one that works:

```
docker run --network host moov/fedtest -address http://localhost:8086 -routing-number 273976369
```

## Using current data with Docker

The image has the bundled 2018 files in `/data/fed`, and it sets these environment variables:

```
FEDACH_DATA_PATH=/data/fed/FedACHdir.txt
FEDWIRE_DATA_PATH=/data/fed/fpddir.txt
```

So a container that you start with no other settings serves the old 2018 data. To serve current data, put your files in a directory on the host, mount the directory in the container, and set `INITIAL_DATA_DIRECTORY` to the mount path:

```
docker run -p 8086:8086 -p 127.0.0.1:9096:9096 \
  -v ./current:/fed-data:ro \
  -e INITIAL_DATA_DIRECTORY=/fed-data \
  moov/fed:latest
```

The directory must hold a file with one of the expected names. For each list, Fed uses the first name in this order that exists in the directory (the other files are ignored, and the server logs the file that it chose):

| List | File names, in order of precedence |
|------|------------------------------------|
| FedACH | `FedACHdir.txt`, `fedachdir.json`, `fedach.txt`, `fedach.json` |
| Fedwire | `fpddir.txt`, `fpddir.json`, `fedwire.txt`, `fedwire.json` |

The server logs the chosen file at startup, for example `using /fed-data/FedACHdir.txt from INITIAL_DATA_DIRECTORY`.

The same setup with Docker Compose (the repository has a [`docker-compose.yml`](https://github.com/moov-io/fed/blob/master/docker-compose.yml) that you can start from):

```yaml
services:
  fed:
    image: moov/fed:latest
    ports:
      - "8086:8086"
      - "127.0.0.1:9096:9096"
    environment:
      INITIAL_DATA_DIRECTORY: /fed-data
    volumes:
      - ./current:/fed-data:ro
```

```
docker compose up -d
```

You can also mount your files over `/data/fed` with the names `FedACHdir.txt` and `fpddir.txt`, or point `FEDACH_DATA_PATH` and `FEDWIRE_DATA_PATH` at your files.

To download the files from Federal Reserve eServices when the container starts, set the download credentials instead of a volume (see [Federal Reserve eServices download code](https://github.com/moov-io/fed#federal-reserve-eservices-download-code)). Both values are required:

```
docker run -p 8086:8086 -p 127.0.0.1:9096:9096 \
  -e FRB_ROUTING_NUMBER=123456780 \
  -e FRB_DOWNLOAD_CODE=<download-code> \
  moov/fed:latest
```

In Compose, put the same two variables in `environment:`.

Fed reads the data one time, when it starts. **Restart the container to reload** a new file or to download a new copy:

```
docker restart <container>
# or, with Compose
docker compose restart fed
```

If the data is older than one year, the server logs a warning at startup that has the path of the file in use, for example `FedACH data is stale: latest record date is 2018-11-30; replace /fed-data/FedACHdir.txt with a current directory file`.

## Docker Compose

The repository has a [`docker-compose.yml`](https://github.com/moov-io/fed/blob/master/docker-compose.yml) with one service named `fed`:

```
docker compose up -d
curl localhost:8086/ping
docker compose down
```

Add the `environment` and `volumes` settings from [Using current data with Docker](#using-current-data-with-docker) to serve current data.

## Search the API

Start the server, then call the search routes on port `8086`. The `routingNumber` parameter takes 9 digits for an exact match. A value of 2 to 8 digits works in one of two ways. When `routingNumber` is the only search parameter (with or without `limit`), Fed ranks the routing numbers by how close they are to your value (Jaro-Winkler similarity, which favors numbers that start with the same digits) and returns the closest ones first, so a result is not guaranteed to start with your digits. When you combine it with `name`, Fed first finds the institutions that match the name, and then keeps only the ones whose routing number starts with your digits. A search that combines `routingNumber` with `state`, `city` or `postalCode` but has no `name` returns no participants, so add a `name` to a combined search. A search returns up to 100 results by default. Use `limit` to change that (the largest value is 500). For example, `?routingNumber=12345` and `?state=IA` each return 100 results.

A search with no match returns HTTP 200 with only the `stats` field.

### **ACH routing number example**

Fed can be used to look up Financial Institutions for Automated Clearing House ([ACH](https://en.wikipedia.org/wiki/Automated_Clearing_House)) transfers by their routing number (`?routingNumber=...`):

```
curl "localhost:8086/fed/ach/search?routingNumber=273976369"
```

```
{
  "achParticipants": [
    {
      "routingNumber": "273976369",
      "officeCode": "O",
      "servicingFRBNumber": "071000301",
      "recordTypeCode": "1",
      "revised": "041513",
      "newRoutingNumber": "000000000",
      "customerName": "VERIDIAN CREDIT UNION",
      "achLocation": {
        "address": "1827 ANSBOROUGH",
        "city": "WATERLOO",
        "state": "IA",
        "postalCode": "50702",
        "postalCodeExtension": "0000"
      },
      "phoneNumber": "3192878332",
      "statusCode": "1",
      "viewCode": "1",
      "cleanName": "VERIDIAN CREDIT UNION"
    }
  ],
  "stats": {
    "records": 18198,
    "latest": "2018-11-30T00:00:00Z"
  }
}
```

### **Wire routing number example**

Fed can be used to look up Financial Institutions for [Fedwire](https://en.wikipedia.org/wiki/Fedwire) messages by their routing number (`?routingNumber=...`):

```
curl "localhost:8086/fed/wire/search?routingNumber=273976369"
```

```
{
  "wireParticipants": [
    {
      "routingNumber": "273976369",
      "telegraphicName": "VERIDIAN",
      "customerName": "VERIDIAN CREDIT UNION",
      "wireLocation": {
        "city": "WATERLOO",
        "state": "IA"
      },
      "fundsTransferStatus": "Y",
      "fundsSettlementOnlyStatus": " ",
      "bookEntrySecuritiesTransferStatus": "N",
      "date": "20141107",
      "cleanName": "VERIDIAN CREDIT UNION"
    }
  ],
  "stats": {
    "records": 7693,
    "latest": "2018-12-03T00:00:00Z"
  }
}
```
