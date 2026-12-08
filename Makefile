SHELL := bash -o pipefail
.DEFAULT_GOAL := help
.DELETE_ON_ERROR:
.SUFFIXES:
MAKEFLAGS += --warn-undefined-variables

# Tag the base by a hash of Dockerfile-base, the same way cloudbuild.yaml does.
BASE_TAG := $(shell (sha256sum Dockerfile-base 2>/dev/null || shasum -a 256 Dockerfile-base) | cut -c1-12)
# The base image that build-docker-image builds on.
BASE_IMAGE ?= emojivoto-base:dockerfile-$(BASE_TAG)
# The tag build-docker-image gives the app image.
IMAGE ?= emojivoto:local

.PHONY: help
help: ## Show this help
	@awk 'BEGIN { FS = ":.*## " } \
		/^##@ / { printf "\n%s\n", substr($$0, 5) } \
		/^[a-zA-Z0-9_.\/-]+:([^=]|$$).*## / { printf "  %-26s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

##@ Build

.PHONY: build
build: build-web build-emoji-svc build-voting-svc ## Generate protos, test, and build every service and the webapp

.PHONY: build-web
build-web: ## Build the web service, vote-bot, and webapp bundle
	$(MAKE) -C emojivoto-web

.PHONY: build-emoji-svc
build-emoji-svc: ## Build the emoji service
	$(MAKE) -C emojivoto-emoji-svc

.PHONY: build-voting-svc
build-voting-svc: ## Build the voting service
	$(MAKE) -C emojivoto-voting-svc

##@ Docker

.PHONY: build-base-docker-image
build-base-docker-image: ## Build the Go and Node base image
	docker build . -f Dockerfile-base -t "$(BASE_IMAGE)" --progress plain

.PHONY: build-docker-image
build-docker-image: build-base-docker-image ## Build the app image, tagged IMAGE (default emojivoto:local)
	docker build . --build-arg BASE_IMAGE="$(BASE_IMAGE)" -t "$(IMAGE)" --progress plain

.PHONY: deploy-to-docker-compose
deploy-to-docker-compose: build-docker-image ## Build the app image and run it with docker compose
	EMOJIVOTO_IMAGE="$(IMAGE)" docker compose up -d --force-recreate
