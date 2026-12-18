---
layout: page
title: Kubernetes
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Kubernetes

The following snippet runs the Fed Server on [Kubernetes](https://kubernetes.io/docs/tutorials/kubernetes-basics/) in the `apps` namespace. You can reach the fed instance at the following URL from inside the cluster.

```
# Needs to be ran from inside the cluster
$ curl http://fed.apps.svc.cluster.local:8086/ping
PONG
```

Kubernetes manifest - save in a file (`fed.yaml`) and apply with `kubectl apply -f fed.yaml`.

Notes on the manifest:

- The image tag is pinned. Replace `v0.16.4` with the [release](https://github.com/moov-io/fed/releases) you want to run.
- With no other settings, the image serves the bundled 2018 data. To serve current data, either set `FRB_ROUTING_NUMBER` and `FRB_DOWNLOAD_CODE` (use a `Secret`), or mount a volume that has your files and set `INITIAL_DATA_DIRECTORY`. The manifest has the volume as comments. See [Operating Fed](../operating-fed/) for the order Fed uses to pick the data.
- Fed reads the data one time, when it starts. After you change the files in the volume, restart the pods (for example `kubectl -n apps rollout restart deployment/fed`).
- Both probes use `/ping` on the HTTP port (`8086`). `/ping` answers only after Fed loads the data and the HTTP server listens, so the pod gets traffic only when it can answer searches, and it restarts if the HTTP server stops. The admin routes `/live` and `/ready` on port `9096` do not check the HTTP server, and they answer while Fed loads the data, so the manifest does not use them.
- The `startupProbe` gives Fed time to download the directory from Federal Reserve eServices. The ACH and Wire downloads run one after the other, and each can take more than a minute. The probe allows 300 seconds.
- The Service exposes the admin port `9096` inside the cluster for metrics. The admin port has Go pprof routes on by default. Do not expose it outside the cluster, and set `HTTP_ADMIN_PPROF_ENABLED=false` if you do not need profiling.

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: apps
---
apiVersion: v1
kind: Service
metadata:
  name: fed
  namespace: apps
spec:
  type: ClusterIP
  selector:
    app: fed
  ports:
    - name: http
      protocol: TCP
      port: 8086
      targetPort: 8086
    - name: metrics
      protocol: TCP
      port: 9096
      targetPort: 9096
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fed
  namespace: apps
  labels:
    app: fed
spec:
  replicas: 1
  selector:
    matchLabels:
      app: fed
  template:
    metadata:
      labels:
        app: fed
    spec:
      containers:
        - name: fed
          image: moov/fed:v0.16.4
          imagePullPolicy: IfNotPresent
          ports:
            - name: http
              containerPort: 8086
              protocol: TCP
            - name: metrics
              containerPort: 9096
              protocol: TCP
          env:
            - name: HTTP_ADMIN_PPROF_ENABLED
              value: "false"
            # To serve current data from a volume, uncomment this value and the volume settings below.
            # - name: INITIAL_DATA_DIRECTORY
            #   value: /fed-data
          # volumeMounts:
          #   - name: fed-data
          #     mountPath: /fed-data
          #     readOnly: true
          resources:
            limits:
              cpu: 500m
              memory: 128Mi
            requests:
              cpu: 25m
              memory: 64Mi
          startupProbe:
            httpGet:
              path: /ping
              port: 8086
            periodSeconds: 5
            failureThreshold: 60
          readinessProbe:
            httpGet:
              path: /ping
              port: 8086
            periodSeconds: 10
          livenessProbe:
            httpGet:
              path: /ping
              port: 8086
            periodSeconds: 10
      # volumes:
      #   - name: fed-data
      #     persistentVolumeClaim:
      #       claimName: fed-data
      restartPolicy: Always
```
