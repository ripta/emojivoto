include ./common.mk

.PHONY: web emoji-svc voting-svc integration-tests push

all: build integration-tests

# Tag the base by a hash of Dockerfile-base, the same way cloudbuild.yaml does.
BASE_TAG := $(shell (sha256sum Dockerfile-base 2>/dev/null || shasum -a 256 Dockerfile-base) | cut -c1-12)
BASE_IMAGE ?= ripta/emojivoto-base:dockerfile-$(BASE_TAG)

build-base-docker-image:
	docker build . -f Dockerfile-base -t "$(BASE_IMAGE)" --progress plain

build-docker-image: build-base-docker-image
	docker build . --build-arg BASE_IMAGE="$(BASE_IMAGE)" -t "ripta/emojivoto:$(IMAGE_TAG)" --progress plain

web:
	$(MAKE) -C emojivoto-web

emoji-svc:
	$(MAKE) -C emojivoto-emoji-svc

voting-svc:
	$(MAKE) -C emojivoto-voting-svc

build: web emoji-svc voting-svc

multi-arch:
	$(MAKE) -C emojivoto-web build-multi-arch
	$(MAKE) -C emojivoto-emoji-svc build-multi-arch
	$(MAKE) -C emojivoto-voting-svc build-multi-arch

deploy-to-minikube:
	$(MAKE) -C emojivoto-web build-container
	$(MAKE) -C emojivoto-emoji-svc build-container
	$(MAKE) -C emojivoto-voting-svc build-container
	kubectl delete -f emojivoto.yml || echo "ok"
	kubectl apply -f emojivoto.yml

deploy-to-docker-compose:
	docker-compose stop
	docker-compose rm -vf
	$(MAKE) -C emojivoto-web build-container
	$(MAKE) -C emojivoto-emoji-svc build-container
	$(MAKE) -C emojivoto-voting-svc build-container
	docker-compose -f ./docker-compose.yml up -d

push-%:
	docker push buoyantio/emojivoto-$*:$(IMAGE_TAG)

push: push-svc-base push-emoji-svc push-voting-svc push-web
