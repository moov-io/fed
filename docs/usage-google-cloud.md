---
layout: page
title: Google Cloud Run
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Google Cloud Run

To get started in a hosted environment you can deploy this project to the Google Cloud Platform.

From your [Google Cloud dashboard](https://console.cloud.google.com/home/dashboard) create a new project and call it:
```
moov-fed-demo
```

Enable the [Artifact Registry](https://cloud.google.com/artifact-registry/docs/docker/store-docker-container-images) and Cloud Run APIs for your project and associate a [billing account](https://cloud.google.com/billing/docs/how-to/manage-billing-account) if needed. Then, open the Cloud Shell terminal and run the following commands, substituting your unique project ID and a region close to you (for example `us-central1`):

```
gcloud services enable artifactregistry.googleapis.com run.googleapis.com

gcloud artifacts repositories create moov \
  --repository-format=docker \
  --location=us-central1 \
  --description="Docker images"

gcloud auth configure-docker us-central1-docker.pkg.dev

docker pull moov/fed
docker tag moov/fed us-central1-docker.pkg.dev/<PROJECT-ID>/moov/fed
docker push us-central1-docker.pkg.dev/<PROJECT-ID>/moov/fed
```

Deploy the container to Cloud Run. Fed listens on port `8086`, so set `--port 8086`:
```
gcloud run deploy fed --image us-central1-docker.pkg.dev/<PROJECT-ID>/moov/fed --port 8086 --region us-central1
```

You can also deploy the public image directly, without a copy in Artifact Registry:

```
gcloud run deploy fed --image docker.io/moov/fed:v0.16.4 --port 8086 --region us-central1
```

Upon a successful deploy you will be given a URL where the API has been deployed:

```
https://YOUR-FED-APP-URL.a.run.app
```

The service serves the bundled 2018 data unless you set the data variables. To serve current data, set `FRB_ROUTING_NUMBER` and `FRB_DOWNLOAD_CODE` (for example with `--set-env-vars`, or better, with `--set-secrets` for the download code) or mount a volume and set `INITIAL_DATA_DIRECTORY`. See [Using current data with Docker](../usage-docker/#using-current-data-with-docker) and [Operating Fed](../operating-fed/).

Now you can ping the server:
```
curl https://YOUR-FED-APP-URL.a.run.app/ping
```
You should get this response:
```
PONG
```