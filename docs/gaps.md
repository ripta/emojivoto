# Gaps

This fork is a demo. The goal is that it runs, shows what it is meant to
show, and stays current. It does not need production hardening.

Findings are ranked by impact, most first. Line references are as of
`ba80335`.

## Ranked findings

### 1. The fork's image cannot serve the UI

Fixed: the image ships `dist/` and the favicon in `/usr/share/emojivoto`, its
working directory.

The final stage of [`Dockerfile`](../Dockerfile) copies only the four
binaries. The web server reads `dist/index_bundle.js` and `./web/favicon.ico`
relative to its working directory
([`web.go:354`](../emojivoto-web/web/web.go#L354),
[`web.go:362`](../emojivoto-web/web/web.go#L362),
[`web.go:405`](../emojivoto-web/web/web.go#L405)). The image sets no
`WORKDIR` and no entrypoint. Requests to `/js` would panic on the missing
bundle.

### 2. Nothing deploys the fork's image

Fixed: the manifests and compose file run `ghcr.io/ripta/emojivoto`, pinned
to v14, and name a command per container. A GitHub Actions workflow publishes
it. The `version` labels are gone.

Cloud Build pushes `gcr.io/$PROJECT_ID/emojivoto:commit-*`. Every manifest
still runs upstream's images:

- [`kustomize/deployment/`](../kustomize/deployment/) uses
  `docker.l5d.io/buoyantio/*:v11`.
- [`docker-compose.yml`](../docker-compose.yml) uses `buoyantio/*:v11`.
- The README's "Via URL" step applies `github.com/BuoyantIO/emojivoto`.

Those images predate the OpenTelemetry and React 19 work. Tags also
disagree: `IMAGE_TAG` in [`common.mk`](../common.mk) is v13, the manifests
say v11.

The fork builds one image holding all four binaries. Upstream built one
image per service. The manifests need a `command` per container to match.

### 3. The doughnut failure is off

Fixed: the manifests and compose file set `FAILURE_RATE=1.0` on voting.

The UI says voting for doughnut "always returns an error"
([`Vote.jsx`](../emojivoto-web/webapp/js/components/Vote.jsx)). Upstream's
training commit (`c8a51d8`) made that failure opt-in through `FAILURE_RATE`
([`api.go:36`](../emojivoto-voting-svc/api/api.go#L36)). No manifest sets it.
The deliberate failure is what mesh demos point at, so the demo has lost its
main story.

### 4. The error page says 404 for a 500

The failure page shows a "404" heading
([`Vote.jsx`](../emojivoto-web/webapp/js/components/Vote.jsx)). The response
is a 500. A mesh demo that shows the wrong status teaches the wrong lesson.
Upstream agreed to replace it with generic "an error occurred" text.

### 5. The documented build and deploy paths are broken

Fixed: the dead targets and `Dockerfile-multi-arch` are gone.
`deploy-to-docker-compose` builds the single image and runs it.

Read, not run:

- `make deploy-to-minikube` applies `emojivoto.yml`, which does not exist
  ([`Makefile:33-38`](../Makefile#L33-L38)).
- `make all` depends on `integration-tests`, which does not exist.
- `make push` depends on `push-svc-base`, and pushes to `buoyantio/`.
- `build-container` in [`common.mk`](../common.mk) builds the default
  `Dockerfile` without `BASE_IMAGE`. So `make deploy-to-docker-compose` fails
  too.
- `Dockerfile-multi-arch` uses Go 1.15 and is excluded from Dependabot as
  unbuildable. The README's release steps still go through it.

### 6. The Linkerd instructions are from the 2.8 era

This is from memory and needs checking against current linkerd.io.

- Current Linkerd needs `linkerd install --crds` before `linkerd install`.
  The README skips it.
- `ServiceProfile` is giving way to `HTTPRoute`. The README's "Testing
  Linkerd Service Profiles" section teaches only `ServiceProfile`.
- Fixed: `training/` held course files for Linkerd 2.8, including SMI
  `TrafficSplit`. It is deleted (see Decisions).

### 7. Kustomize overlays are stale

- Fixed: `kubectl kustomize kustomize/statefulset` failed with
  `cannot unmarshal string into ... types.Patch`. The bare-string `patches:`
  entry was the cause. Its patch file also lacked the namespace.
- Fixed: every overlay used deprecated `bases` and `patchesJson6902`. They
  now use `resources` and `patches`. All five render with kustomize v5.7.1.
  None has been applied to a cluster.
- [`kustomize/tracing/patch.yml`](../kustomize/tracing/patch.yml) targets an
  OpenCensus collector that the repo does not provide. It also uses Linkerd's
  old `trace-collector` annotation.

### 8. CI checks too little

Cloud Build runs the Go tests inside `make build`. It does not run
`go vet`, and it does not render the overlays. A render step would have
caught the statefulset failure in finding 7.

### 9. Local dev from a fresh clone skips protoc

`gen/` is gitignored, and every service imports `gen/proto`. The README's
`go run` steps fail until protoc runs. The README pins protoc-gen-go v1.27.1
and protoc-gen-go-grpc v1.1.0. The Dockerfile installs whatever Debian ships.

### 10. Metrics are uneven, and there is no pprof

- The web service has no `/metrics`. Emoji and voting have one on
  `PROM_PORT`.
- The README says voting exposes metrics "by default". There is no default
  port, and emoji exposes metrics too.
- Upstream maintainers agreed to serve pprof and Prometheus together on one
  admin port. That would give profilers something to scrape.

### 11. Upstream's identity is in the page

- `indexHandler` embeds Buoyant's Google Analytics tag
  ([`web.go:327-332`](../emojivoto-web/web/web.go#L327-L332)). It is a
  Universal Analytics ID, a product Google has shut down. It is also not
  ours.
- The footers say "© 2017 Buoyant" and "© 2018 Buoyant".

### 12. Small correctness fixes

- The vote handler's switch has no default case
  ([`web.go:108-309`](../emojivoto-web/web/web.go#L108-L309)). A valid emoji
  missing from the switch returns 200 and records nothing. The counts match
  today (100 cases, 100 RPCs), but nothing checks that.
- vote-bot ignores the HTTP status, and it puts the shortcode in the URL
  unescaped
  ([`main.go:134`](../emojivoto-web/cmd/vote-bot/main.go#L134)).
- The app works only at the site root. The index loads `/js`, and webpack's
  `publicPath` is `dist/`. Behind `kubectl proxy` the page is blank.

### 13. The README omits the demo knobs

`FAILURE_RATE`, `ARTIFICIAL_DELAY`, `MESSAGE_OF_THE_DAY`, `TTL`,
`REQUEST_RATE`, `HOST_OVERRIDE` and the `OTEL_*` variables are not
documented. The README does not explain the 100 per-emoji RPCs either. They
exist so per-route metrics have something to show. `kubectl port-forward`
is also missing as an alternative to `minikube service`.

## Out of scope

These are real, but they are hardening a demo does not need.

- Votes live in memory, so a restart or a second voting replica resets or
  splits the leaderboard.
- No deployment sets probes, resource limits or a `securityContext`.
- The daemonset and job overlays change workload semantics. The job overlay
  turns servers into Jobs that never finish.
- The leaderboard calls `FindByShortcode` once per result. The fan-out is
  useful in a trace.
- Some emoji rendered as boxes on 2017-era systems. That is moot now.

## Decisions

### Overlays: keep and fix

The daemonset, statefulset and job overlays check how a mesh handles each
workload kind. They are fixed (finding 7), and the README now has a
"Workload variants" section.

### `training/`: deleted

It came from one upstream commit (`c8a51d8`, 2021) for the LinuxFoundationX
course LFS143x, "Introduction to Service Mesh with Linkerd". It held that
course's exercise files:

- SMI `TrafficSplit` canaries, which left Linkerd core.
- An `extensions/v1beta1` Ingress, which Kubernetes 1.22 removed.
- A full Linkerd stable-2.8.1 identity deployment with debug logging.
- `ServiceProfile`s, which the README already shows how to generate.

Nothing linked to it from this repo. The course pins upstream's
`linux-training` branch, not this fork. The parts that still matter are the
`FAILURE_RATE`, `ARTIFICIAL_DELAY` and `MESSAGE_OF_THE_DAY` settings, and
those live in the Go code.

### Publishing: images and manifests on GHCR

Replaces the README step that copies rendered YAML into the Linkerd website
repo.

- Images go to `ghcr.io/ripta/emojivoto:<tag>`, built for amd64 and arm64.
- Rendered manifests, with that image tag pinned, go to GHCR as an OCI
  artifact. `oras push` or `flux push artifact` does this. Flux reads it with
  an `OCIRepository`. Others run `oras pull`, then `kubectl apply`.
- `kubectl` cannot apply from an OCI reference. So the same YAML is also
  attached to the GitHub release, which allows
  `kubectl apply -f https://github.com/ripta/emojivoto/releases/download/<tag>/emojivoto.yml`.
- `kubectl apply -k github.com/ripta/emojivoto/kustomize/deployment?ref=<tag>`
  works with nothing published.

What it needs:

- A GitHub Actions release workflow that runs on a tag. It pushes to GHCR
  with the built-in `GITHUB_TOKEN` and `packages: write`. Actions won over
  Cloud Build, which would need a GitHub token in Secret Manager. Cloud Build
  stays as the PR and main build.
- GHCR packages start private. Each package is made public once, in its
  settings.
- Findings 1 and 2 first. The image must serve the UI. The manifests must
  name the single image and set a `command` per container.
- A pinned image tag in the base, set with kustomize's `images:` field.
