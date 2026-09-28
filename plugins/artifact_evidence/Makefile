# artifact_evidence 插件镜像构建 / 推送（在本目录执行）
#
# 默认推到阿里云 ACR godev（基座 + 插件同前缀，避免本地缓存清掉后重打）：
#   registry.cn-hangzhou.aliyuncs.com/godev/plugin_<name>:latest
#   registry.cn-hangzhou.aliyuncs.com/godev/lang-* / runtime-* / trivy:*
#
# 本地联调可覆盖：
#   make push-all REGISTRY=127.0.0.1:5001/base PLUGIN_REGISTRY=127.0.0.1:5001/base
#
# 可选基础设施：deploy/local-ci-infra/docker-compose.yml

DOCKER   ?= docker
REGISTRY ?= registry.cn-hangzhou.aliyuncs.com/godev
ACR_REGISTRY ?= registry.cn-hangzhou.aliyuncs.com/godev
PLUGIN_REGISTRY ?= $(REGISTRY)
TAG      ?= latest
TARGET_ARCH ?=
# 国内加速：apk/apt 默认阿里云；海外可覆盖为空官方域名
ALPINE_MIRROR ?= mirrors.aliyun.com
DEBIAN_MIRROR ?= mirrors.aliyun.com

BUILD    = $(DOCKER) build --pull=false --build-arg BASE_REGISTRY=$(REGISTRY)
ifneq ($(strip $(PLATFORM)),)
BUILD    = $(DOCKER) build --platform $(PLATFORM) --pull=false --build-arg BASE_REGISTRY=$(REGISTRY)
endif

base_img = $(REGISTRY)/$(1)
plugin_img = $(PLUGIN_REGISTRY)/plugin_$(1)

COMMON_IMAGES = register_artifact image_scan sbom signature
GO_IMAGES     = go_unit_test go_coverage go_code_quality go_sast go_sca
JAVA_IMAGES   = java_unit_test java_coverage java_code_quality java_sast java_sca
NODE_IMAGES   = node_unit_test node_coverage node_code_quality node_sast node_sca
PYTHON_IMAGES = python_unit_test python_coverage python_code_quality python_sast python_sca
RUST_IMAGES   = rust_unit_test rust_coverage rust_code_quality rust_sast rust_sca
PHP_IMAGES    = php_unit_test php_coverage php_code_quality php_sast php_sca

BASE_IMAGES = \
	runtime-alpine:latest \
	runtime-bookworm:latest \
	trivy:latest \
	lang-java:17 \
	lang-node:20 \
	lang-go:1.25 \
	lang-python:3.12 \
	lang-rust:1 \
	lang-php:8.3

.PHONY: help ensure-tools seed-trivy-db build-base push-base build-all push-all \
	build-common push-common build-go push-go build-java push-java \
	build-node push-node build-python push-python build-rust push-rust \
	build-php push-php test

help:
	@echo "artifact_evidence image build"
	@echo ""
	@echo "  make ensure-tools        下载缺失工具到 _tools/（网络不稳时优先）"
	@echo "  make seed-trivy-db       仅刷新 _tools/trivy-db"
	@echo "  make build-base          L0/L1 基座镜像（runtime / lang / trivy）"
	@echo "  make push-base           构建并推送基座到 REGISTRY"
	@echo "  make build-all           build-base + 全部插件"
	@echo "  make push-all            build-all 并推送插件到 PLUGIN_REGISTRY"
	@echo ""
	@echo "  make build-{common,go,java,node,python,rust,php}"
	@echo "  make push-{common,go,java,node,python,rust,php}"
	@echo "  make test                go test 各插件包"
	@echo ""
	@echo "Variables:"
	@echo "  REGISTRY=$(REGISTRY)           基座镜像前缀（BASE_REGISTRY build-arg）"
	@echo "  PLUGIN_REGISTRY=$(PLUGIN_REGISTRY)  插件镜像前缀"
	@echo "  ACR_REGISTRY=$(ACR_REGISTRY)   生产示例: make push-all PLUGIN_REGISTRY=\$$\(ACR_REGISTRY\)"
	@echo "  TAG=$(TAG)  PLATFORM=$(PLATFORM)  TARGET_ARCH=$(TARGET_ARCH)"

ensure-tools:
	TARGET_ARCH=$(TARGET_ARCH) ./scripts/ensure-tools.sh

seed-trivy-db:
	@test -x _tools/trivy || $(MAKE) ensure-tools
	mkdir -p _tools/trivy-db
	TRIVY_CACHE_DIR="$(CURDIR)/_tools/trivy-db" \
	  _tools/trivy image --download-db-only \
	  --db-repository $${TRIVY_DB_REPOSITORY:-ghcr.nju.edu.cn/aquasecurity/trivy-db}

build-base: ensure-tools
	$(DOCKER) build --pull=false --build-arg ALPINE_MIRROR=$(ALPINE_MIRROR) -f _base/runtime-alpine/Dockerfile -t $(call base_img,runtime-alpine:latest) .
	$(DOCKER) build --pull=false --build-arg DEBIAN_MIRROR=$(DEBIAN_MIRROR) -f _base/runtime-bookworm/Dockerfile -t $(call base_img,runtime-bookworm:latest) .
	$(DOCKER) build --pull=false --build-arg ALPINE_MIRROR=$(ALPINE_MIRROR) -f _base/trivy/Dockerfile -t $(call base_img,trivy:latest) .
	$(DOCKER) build --pull=false --build-arg BASE_REGISTRY=$(REGISTRY) -f _base/lang-java/Dockerfile -t $(call base_img,lang-java:17) .
	$(DOCKER) build --pull=false --build-arg BASE_REGISTRY=$(REGISTRY) -f _base/lang-node/Dockerfile -t $(call base_img,lang-node:20) .
	$(DOCKER) build --pull=false -f _base/lang-go/Dockerfile -t $(call base_img,lang-go:1.25) .
	$(DOCKER) build --pull=false --build-arg BASE_REGISTRY=$(REGISTRY) -f _base/lang-python/Dockerfile -t $(call base_img,lang-python:3.12) .
	$(DOCKER) build --pull=false --build-arg DEBIAN_MIRROR=$(DEBIAN_MIRROR) -f _base/lang-rust/Dockerfile -t $(call base_img,lang-rust:1) .
	$(DOCKER) build --pull=false --build-arg ALPINE_MIRROR=$(ALPINE_MIRROR) -f _base/lang-php/Dockerfile -t $(call base_img,lang-php:8.3) .

push-base: build-base
	@for n in $(BASE_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(REGISTRY)/$$n; done

build-all: build-base build-common build-go build-java build-node build-python build-rust build-php
push-all: build-all
	@for n in $(COMMON_IMAGES) $(GO_IMAGES) $(JAVA_IMAGES) $(NODE_IMAGES) $(PYTHON_IMAGES) $(RUST_IMAGES) $(PHP_IMAGES); do \
	  echo "==> push $$n"; $(DOCKER) push $(PLUGIN_REGISTRY)/plugin_$$n:$(TAG); \
	done

build-common:
	$(BUILD) -f register/Dockerfile -t $(call plugin_img,register_artifact):$(TAG) .
	$(BUILD) -f image_scan/Dockerfile -t $(call plugin_img,image_scan):$(TAG) .
	$(BUILD) -f sbom/Dockerfile -t $(call plugin_img,sbom):$(TAG) .
	$(BUILD) -f signature/Dockerfile -t $(call plugin_img,signature):$(TAG) .

push-common: build-common
	@for n in $(COMMON_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

build-go:
	$(BUILD) -f go/go_unit_test/Dockerfile -t $(call plugin_img,go_unit_test):$(TAG) .
	$(BUILD) -f go/go_coverage/Dockerfile -t $(call plugin_img,go_coverage):$(TAG) .
	$(BUILD) -f go/go_code_quality/Dockerfile -t $(call plugin_img,go_code_quality):$(TAG) .
	$(BUILD) -f go/go_sast/Dockerfile -t $(call plugin_img,go_sast):$(TAG) .
	$(BUILD) -f go/go_sca/Dockerfile -t $(call plugin_img,go_sca):$(TAG) .

push-go: build-go
	@for n in $(GO_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

build-java:
	$(BUILD) -f java/java_unit_test/Dockerfile -t $(call plugin_img,java_unit_test):$(TAG) .
	$(BUILD) -f java/java_coverage/Dockerfile -t $(call plugin_img,java_coverage):$(TAG) .
	$(BUILD) -f java/java_code_quality/Dockerfile -t $(call plugin_img,java_code_quality):$(TAG) .
	$(BUILD) -f java/java_sast/Dockerfile -t $(call plugin_img,java_sast):$(TAG) .
	$(BUILD) -f java/java_sca/Dockerfile -t $(call plugin_img,java_sca):$(TAG) .

push-java: build-java
	@for n in $(JAVA_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

build-node:
	$(BUILD) -f node/node_unit_test/Dockerfile -t $(call plugin_img,node_unit_test):$(TAG) .
	$(BUILD) -f node/node_coverage/Dockerfile -t $(call plugin_img,node_coverage):$(TAG) .
	$(BUILD) -f node/node_code_quality/Dockerfile -t $(call plugin_img,node_code_quality):$(TAG) .
	$(BUILD) -f node/node_sast/Dockerfile -t $(call plugin_img,node_sast):$(TAG) .
	$(BUILD) -f node/node_sca/Dockerfile -t $(call plugin_img,node_sca):$(TAG) .

push-node: build-node
	@for n in $(NODE_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

build-python:
	$(BUILD) -f python/python_unit_test/Dockerfile -t $(call plugin_img,python_unit_test):$(TAG) .
	$(BUILD) -f python/python_coverage/Dockerfile -t $(call plugin_img,python_coverage):$(TAG) .
	$(BUILD) -f python/python_code_quality/Dockerfile -t $(call plugin_img,python_code_quality):$(TAG) .
	$(BUILD) -f python/python_sast/Dockerfile -t $(call plugin_img,python_sast):$(TAG) .
	$(BUILD) -f python/python_sca/Dockerfile -t $(call plugin_img,python_sca):$(TAG) .

push-python: build-python
	@for n in $(PYTHON_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

build-rust:
	$(BUILD) -f rust/rust_unit_test/Dockerfile -t $(call plugin_img,rust_unit_test):$(TAG) .
	$(BUILD) -f rust/rust_coverage/Dockerfile -t $(call plugin_img,rust_coverage):$(TAG) .
	$(BUILD) -f rust/rust_code_quality/Dockerfile -t $(call plugin_img,rust_code_quality):$(TAG) .
	$(BUILD) -f rust/rust_sast/Dockerfile -t $(call plugin_img,rust_sast):$(TAG) .
	$(BUILD) -f rust/rust_sca/Dockerfile -t $(call plugin_img,rust_sca):$(TAG) .

push-rust: build-rust
	@for n in $(RUST_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

build-php:
	$(BUILD) -f php/php_unit_test/Dockerfile -t $(call plugin_img,php_unit_test):$(TAG) .
	$(BUILD) -f php/php_coverage/Dockerfile -t $(call plugin_img,php_coverage):$(TAG) .
	$(BUILD) -f php/php_code_quality/Dockerfile -t $(call plugin_img,php_code_quality):$(TAG) .
	$(BUILD) -f php/php_sast/Dockerfile -t $(call plugin_img,php_sast):$(TAG) .
	$(BUILD) -f php/php_sca/Dockerfile -t $(call plugin_img,php_sca):$(TAG) .

push-php: build-php
	@for n in $(PHP_IMAGES); do echo "==> push $$n"; $(DOCKER) push $(call plugin_img,$$n):$(TAG); done

test:
	@set -e; \
	for d in go/go_* java/java_* node/node_* python/python_* rust/rust_* php/php_* register image_scan sbom signature; do \
	  if [ -f "$$d/go.mod" ]; then \
	    echo "=== $$d ==="; \
	    (cd "$$d" && GOWORK=off go test .); \
	  fi; \
	done
