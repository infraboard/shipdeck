# artifact_evidence 插件镜像构建（在本目录执行）
#   make build-all | build-common | build-go | build-java | build-node | build-python | test

DOCKER ?= docker
BUILD  = $(DOCKER) build --pull=false

.PHONY: help build-all build-common build-go build-java build-node build-python test

help:
	@echo "Targets: build-all build-common build-go build-java build-node build-python test"

build-all: build-common build-go build-java build-node build-python

build-common:
	$(BUILD) -f register/Dockerfile -t register_artifact:latest .
	$(BUILD) -f image_scan/Dockerfile -t image_scan:latest .
	$(BUILD) -f sbom/Dockerfile -t sbom:latest .
	$(BUILD) -f signature/Dockerfile -t signature:latest .

build-go:
	$(BUILD) -f go/go_unit_test/Dockerfile -t go_unit_test:latest .
	$(BUILD) -f go/go_coverage/Dockerfile -t go_coverage:latest .
	$(BUILD) -f go/go_code_quality/Dockerfile -t go_code_quality:latest .
	$(BUILD) -f go/go_sast/Dockerfile -t go_sast:latest .
	$(BUILD) -f go/go_sca/Dockerfile -t go_sca:latest .

build-java:
	$(BUILD) -f java/java_unit_test/Dockerfile -t java_unit_test:latest .
	$(BUILD) -f java/java_coverage/Dockerfile -t java_coverage:latest .
	$(BUILD) -f java/java_code_quality/Dockerfile -t java_code_quality:latest .
	$(BUILD) -f java/java_sast/Dockerfile -t java_sast:latest .
	$(BUILD) -f java/java_sca/Dockerfile -t java_sca:latest .

build-node:
	$(BUILD) -f node/node_unit_test/Dockerfile -t node_unit_test:latest .
	$(BUILD) -f node/node_coverage/Dockerfile -t node_coverage:latest .
	$(BUILD) -f node/node_code_quality/Dockerfile -t node_code_quality:latest .
	$(BUILD) -f node/node_sast/Dockerfile -t node_sast:latest .
	$(BUILD) -f node/node_sca/Dockerfile -t node_sca:latest .

build-python:
	$(BUILD) -f python/python_unit_test/Dockerfile -t python_unit_test:latest .
	$(BUILD) -f python/python_coverage/Dockerfile -t python_coverage:latest .
	$(BUILD) -f python/python_code_quality/Dockerfile -t python_code_quality:latest .
	$(BUILD) -f python/python_sast/Dockerfile -t python_sast:latest .
	$(BUILD) -f python/python_sca/Dockerfile -t python_sca:latest .

test:
	@set -e; \
	for d in go/go_* java/java_* node/node_* python/python_* register image_scan sbom signature; do \
	  if [ -f "$$d/go.mod" ]; then \
	    echo "=== $$d ==="; \
	    (cd "$$d" && GOWORK=off go test .); \
	  fi; \
	done
