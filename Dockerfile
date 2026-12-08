# The base image, built from Dockerfile-base. cloudbuild.yaml and the
# Makefile tag it with a hash of that file and pass the full reference.
ARG BASE_IMAGE

# The build stage runs on the builder's own platform and cross-compiles the
# Go binaries for TARGETARCH. The webapp bundle is the same on every
# platform. So a multi-platform build needs no emulation.
FROM --platform=$BUILDPLATFORM ${BASE_IMAGE} AS build
ARG TARGETARCH
WORKDIR /app
COPY . .
RUN apt update && apt install -y unzip protoc-gen-go protoc-gen-go-grpc
RUN make build
RUN mkdir -p /target/usr/bin \
    && cp -p ./emojivoto-emoji-svc/target/emojivoto-emoji-svc /target/usr/bin/ \
    && cp -p ./emojivoto-voting-svc/target/emojivoto-voting-svc /target/usr/bin/ \
    && cp -p ./emojivoto-web/target/emojivoto-vote-bot /target/usr/bin/ \
    && cp -p ./emojivoto-web/target/emojivoto-web /target/usr/bin/ \
    && mkdir -p /target/usr/share/emojivoto \
    && cp -a ./emojivoto-web/target/dist ./emojivoto-web/target/web /target/usr/share/emojivoto/

FROM debian:trixie-slim
COPY --from=build /target/ /
# The web server reads dist/ and web/favicon.ico relative to its working
# directory.
WORKDIR /usr/share/emojivoto
