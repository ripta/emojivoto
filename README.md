# Emoji.voto

A microservice application that allows users to vote for their favorite emoji,
and tracks votes received on a leaderboard. May the best emoji win.

The application is composed of the following 3 services:

* [emojivoto-web](emojivoto-web/): Web frontend and REST API
* [emojivoto-emoji-svc](emojivoto-emoji-svc/): gRPC API for finding and listing emoji
* [emojivoto-voting-svc](emojivoto-voting-svc/): gRPC API for voting and leaderboard

![Emojivoto Topology](assets/emojivoto-topology.png "Emojivoto Topology")

## Running

### In Minikube

Deploy the application to Minikube using the Linkerd2 service mesh.

1. Install the `linkerd` CLI

    ```bash
    curl https://run.linkerd.io/install | sh
    ```

1. Install Linkerd2

    ```bash
    linkerd install | kubectl apply -f -
    ```

1. View the dashboard!

    ```bash
    linkerd dashboard
    ```

1. Inject, Deploy, and Enjoy

    ```bash
    kubectl kustomize kustomize/deployment | \
        linkerd inject - | \
        kubectl apply -f -
    ```

1. Use the app!

    ```bash
    minikube -n emojivoto service web-svc
    ```

### In docker-compose

It's also possible to run the app with docker compose (without Linkerd2).

Run the released image:

```bash
docker compose up -d
```

Or build the image from this checkout and run that:

```bash
make deploy-to-docker-compose
```

The web app will be running on port 8080 of your docker host.

### Via URL

To deploy standalone to an existing cluster, apply a release's manifests:

```bash
kubectl apply -f https://github.com/ripta/emojivoto/releases/latest/download/emojivoto.yml
```

Each release also attaches `emojivoto-daemonset.yml`,
`emojivoto-statefulset.yml`, `emojivoto-job.yml` and `emojivoto-tracing.yml`.

Or apply the kustomization straight from git, at a release tag:

```bash
kubectl apply -k 'github.com/ripta/emojivoto/kustomize/deployment?ref=v14'
```

With Flux, point an `OCIRepository` at
`oci://ghcr.io/ripta/emojivoto-manifests`. Each release pushes the same
manifests there, tagged with its version.

### Images

One image, `ghcr.io/ripta/emojivoto`, holds every binary, for amd64 and
arm64. Each container names the one it runs:

| Command | Component |
| --- | --- |
| `emojivoto-web` | Web frontend and REST API |
| `emojivoto-emoji-svc` | Emoji gRPC service |
| `emojivoto-voting-svc` | Voting gRPC service |
| `emojivoto-vote-bot` | Traffic generator |

### Workload variants

`kustomize/deployment` is the base. The other overlays render the same app
with a different workload kind or extra settings. They are for checking how a
service mesh handles each kind, not for production.

| Overlay | What it changes |
| --- | --- |
| `kustomize/daemonset` | Runs every component as a DaemonSet. |
| `kustomize/statefulset` | Runs every component as a StatefulSet. |
| `kustomize/job` | Runs every component as a Job. The servers never exit, so the Jobs never complete. |
| `kustomize/tracing` | Adds the OTLP endpoint and Linkerd tracing annotations. |

Render or apply any of them the same way as the base:

```bash
kubectl kustomize kustomize/statefulset | linkerd inject - | kubectl apply -f -
```

### Generating some traffic

The `VoteBot` service can generate some traffic for you. It votes on emoji
"randomly" as follows:

- It votes for :doughnut: 15% of the time.
- When not voting for :doughnut:, it picks an emoji at random

If you're running the app using the instructions above, the VoteBot will have
been deployed and will start sending traffic to the vote endpoint.

If you'd like to run the bot manually:

```bash
export WEB_HOST=localhost:8080 # replace with your web location
go run emojivoto-web/cmd/vote-bot/main.go
```

## Building

Building requires that you have protoc-gen-go v1.27.1 and
protoc-gen-go-grpc v1.1.0 on your path. These can be installed by running:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.27.1
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.1.0
```

Then you can set up proto files and build apps by running:

```bash
make build
```

## Releasing a new version

Releases are published by `.github/workflows/release.yml` when a `v*` tag is
pushed.

1. Set the new tag in two places, and merge the change:
    - `newTag` in `kustomize/deployment/kustomization.yml`
    - the default image in `docker-compose.yml`

1. Tag the merge commit and push the tag:

    ```bash
    git tag v15
    git push origin v15
    ```

The workflow fails unless both files name the tag. It then:

- builds the image for amd64 and arm64 and pushes it to
  `ghcr.io/ripta/emojivoto`, as the tag and as `latest`;
- renders every overlay and pushes the manifests to
  `ghcr.io/ripta/emojivoto-manifests` as a Flux OCI artifact;
- creates a GitHub release with the same manifests attached.

New GHCR packages are private. After the first release, make
`emojivoto` and `emojivoto-manifests` public in each package's settings.

## Prometheus Metrics

The emoji and voting services expose Prometheus metrics on the port in
`PROM_PORT`. The manifests set it to `8801`. The voting service's metrics
include the vote count for each emoji.

This can be disabled by unsetting the `PROM_PORT` environment variable.

## Local Development

### Emojivoto webapp

This app is written with React and bundled with webpack.
Use the following to run the emojivoto go services and develop on the frontend.

Start the voting service

```bash
GRPC_PORT=8081 go run emojivoto-voting-svc/cmd/server.go
```

[In a separate terminal window] Start the emoji service

```bash
GRPC_PORT=8082 go run emojivoto-emoji-svc/cmd/server.go
```

[In a separate terminal window] Bundle the frontend assets

```bash
cd emojivoto-web/webapp
yarn install
yarn webpack # one time asset-bundling OR
NODE_ENV=development yarn webpack serve --port 8083 # bundle/serve reloading assets
```

[In a separate terminal window] Start the web service

```bash
export WEB_PORT=8080
export VOTINGSVC_HOST=localhost:8081
export EMOJISVC_HOST=localhost:8082

# if you ran yarn webpack
export INDEX_BUNDLE=emojivoto-web/webapp/dist/index_bundle.js

# if you ran yarn webpack serve
export WEBPACK_DEV_SERVER=http://localhost:8083

# start the webserver
go run emojivoto-web/cmd/server.go
```

[Optional] Start the vote bot for automatic traffic generation.

```bash
export WEB_HOST=localhost:8080
go run emojivoto-web/cmd/vote-bot/main.go
```

View emojivoto

```bash
open http://localhost:8080
```

### Testing Linkerd Service Profiles

[Service Profiles](https://linkerd.io/2/features/service-profiles/) are a
feature of Linkerd that provide per-route functionality such as telemetry,
timeouts, and retries. The Emojivoto application is designed to showcase
Service Profiles by following the instructions below.

#### Generate the ServiceProfile definitions from the `.proto` files

The `emoji` and `voting` services are [gRPC](https://grpc.io/) applications
which have [Protocol Buffers (protobuf)](https://developers.google.com/protocol-buffers)
definition files. These `.proto` files can be used as input to the `linkerd
profile` command in order to create the `ServiceProfile` definition yaml files.
The [Linkerd Service Profile documentation](https://linkerd.io/2/tasks/setting-up-service-profiles/#protobuf)
outlines the steps necessary to create the yaml files, and these are the
commands you can use from the root of this repository:

```
linkerd profile --proto proto/Emoji.proto emoji-svc -n emojivoto
```
```
linkerd profile --proto proto/Voting.proto voting-svc -n emojivoto
```

Each of these commands will output yaml that you can write to a file or pipe
directly to `kubectl apply`. For example:

- To write to a file:
```
linkerd profile --proto proto/Emoji.proto emoji-svc -n emojivoto > emoji
-sp.yaml
```

- To apply directly:
```
linkerd profile --proto proto/Voting.proto voting-svc -n emojivoto | \
kubectl apply -f -
```

#### Generate the ServiceProfile definition for the Web deployment

The `web-svc` deployment of emojivoto is a React application that is hosted by a
Go server. We can use [`linkerd profile auto creation`](https://linkerd.io/2/tasks/setting-up-service-profiles/#auto-creation)
to generate the `ServiceProfile` resource for the web-svc with this command:

```bash
linkerd profile -n emojivoto web-svc --tap deploy/web --tap-duration 10s | \
   kubectl apply -f -
```

Now that the service profiles are generated for all the services, you can
observe the per-route metrics for each service on the [Linkerd Dashboard](https://linkerd.io/2/features/dashboard/)
or with the `linkerd routes` command

```bash
linkerd -n emojivoto routes deploy/web-svc --to svc/emoji-svc
```
## License

Copyright 2020 Buoyant, Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License"); you may not use
these files except in compliance with the License. You may obtain a copy of the
License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software distributed
under the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR
CONDITIONS OF ANY KIND, either express or implied. See the License for the
specific language governing permissions and limitations under the License.
