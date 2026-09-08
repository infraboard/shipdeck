# artifact_evidence 插件镜像构建 / 推送（在本目录执行）
#   make build-all | push-all | build-go | push-go | …
#
# 镜像规范：
#   registry.cn-hangzhou.aliyuncs.com/infraboard/plugin_<name>:latest

DOCKER   ?= docker
REGISTRY ?= registry.cn-hangzhou.aliyuncs.com/infraboard
TAG      ?= latest
BUILD    = $(DOCKER) build --pull=false
# 可选：PLATFORM=linux/amd64 make build-all
ifneq ($(strip $(PLATFORM)),)
BUILD    = $(DOCKER) build --platform $(PLATFORM) --pull=false
endif

img = $(REGISTRY)/plugin_$(1):$(TAG)

COMMON_IMAGES = register_artifact image_scan sbom signature
GO_IMAGES     = go_unit_test go_coverage go_code_quality go_sast go_sca
JAVA_IMAGES   = java_unit_test java_coverage java_code_quality java_sast java_sca
NODE_IMAGES   = node_unit_test node_coverage node_code_quality node_sast node_sca
PYTHON_IMAGES = python_unit_test python_coverage python_code_quality python_sast python_sca

.PHONY: help build-all push-all build-common push-common build-go push-go \
	build-java push-java build-node push-node build-python push-python test

help:
	@echo "Targets: build-all push-all build-{common,go,java,node,python} push-* test"
	@echo "REGISTRY=$(REGISTRY) TAG=$(TAG)"

build-all: build-common build-go build-java build-node build-python
push-all: push-common push-go push-java push-node push-python

build-common:
	$(BUILD) -f register/Dockerfile -t $(call img,register_artifact) .
	$(BUILD) -f image_scan/Dockerfile -t $(call img,image_scan) .
	$(BUILD) -f sbom/Dockerfile -t $(call img,sbom) .
	$(BUILD) -f signature/Dockerfile -t $(call img,signature) .

push-common: build-common
	@for n in $(COMMON_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(REGISTRY)/plugin_$$n:$(TAG); done

build-go:
	$(BUILD) -f go/go_unit_test/Dockerfile -t $(call img,go_unit_test) .
	$(BUILD) -f go/go_coverage/Dockerfile -t $(call img,go_coverage) .
	$(BUILD) -f go/go_code_quality/Dockerfile -t $(call img,go_code_quality) .
	$(BUILD) -f go/go_sast/Dockerfile -t $(call img,go_sast) .
	$(BUILD) -f go/go_sca/Dockerfile -t $(call img,go_sca) .

push-go: build-go
	@for n in $(GO_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(REGISTRY)/plugin_$$n:$(TAG); done

build-java:
	$(BUILD) -f java/java_unit_test/Dockerfile -t $(call img,java_unit_test) .
	$(BUILD) -f java/java_coverage/Dockerfile -t $(call img,java_coverage) .
	$(BUILD) -f java/java_code_quality/Dockerfile -t $(call img,java_code_quality) .
	$(BUILD) -f java/java_sast/Dockerfile -t $(call img,java_sast) .
	$(BUILD) -f java/java_sca/Dockerfile -t $(call img,java_sca) .

push-java: build-java
	@for n in $(JAVA_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(REGISTRY)/plugin_$$n:$(TAG); done

build-node:
	$(BUILD) -f node/node_unit_test/Dockerfile -t $(call img,node_unit_test) .
	$(BUILD) -f node/node_coverage/Dockerfile -t $(call img,node_coverage) .
	$(BUILD) -f node/node_code_quality/Dockerfile -t $(call img,node_code_quality) .
	$(BUILD) -f node/node_sast/Dockerfile -t $(call img,node_sast) .
	$(BUILD) -f node/node_sca/Dockerfile -t $(call img,node_sca) .

push-node: build-node
	@for n in $(NODE_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(REGISTRY)/plugin_$$n:$(TAG); done

build-python:
	$(BUILD) -f python/python_unit_test/Dockerfile -t $(call img,python_unit_test) .
	$(BUILD) -f python/python_coverage/Dockerfile -t $(call img,python_coverage) .
	$(BUILD) -f python/python_code_quality/Dockerfile -t $(call img,python_code_quality) .
	$(BUILD) -f python/python_sast/Dockerfile -t $(call img,python_sast) .
	$(BUILD) -f python/python_sca/Dockerfile -t $(call img,python_sca) .

push-python: build-python
	@for n in $(PYTHON_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(REGISTRY)/plugin_$$n:$(TAG); done

test:
	@set -e; \
	for d in go/go_* java/java_* node/node_* python/python_* register image_scan sbom signature; do \
	  if [ -f "$$d/go.mod" ]; then \
	    echo "=== $$d ==="; \
	    (cd "$$d" && GOWORK=off go test .); \
	  fi; \
	done
