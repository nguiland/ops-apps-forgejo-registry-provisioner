IMG ?= forgejo-registry-provisioner:0.1.0
PLATFORMS ?= linux/amd64,linux/arm64
CONTROLLER_GEN ?= go run sigs.k8s.io/controller-tools/cmd/controller-gen@v0.17.3

.PHONY: tidy test build docker-buildx manifests generate

tidy:
	go mod tidy

test:
	go test ./...

build:
	CGO_ENABLED=0 go build -trimpath -o bin/manager ./cmd

docker-buildx:
	docker buildx build --platform $(PLATFORMS) -t $(IMG) --push .

manifests:
	$(CONTROLLER_GEN) crd rbac:roleName=forgejo-registry-provisioner paths="./..."

generate:
	$(CONTROLLER_GEN) object:headerFile="" paths="./..."
