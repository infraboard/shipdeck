# Module path (must match go.mod)
PKG := github.com/infraboard/shipdeck
# Parent folders (e.g. infraboard/go.work) must not hijack this repo's builds.
# Use a make variable so every recipe can prefix commands (more reliable than export alone).
GOWORK_ENV := GOWORK=off

MOD_DIR := $(shell go env GOPATH)/pkg/mod
PKG_LIST := $(shell $(GOWORK_ENV) go list ${PKG}/... 2>/dev/null | grep -v /vendor/ | grep -v redis)
GO_FILES := $(shell find . -name '*.go' | grep -v /vendor/ | grep -v _test.go)

GIT_TAG := $(shell git describe --tags --exact-match 2>/dev/null || echo "UnTag")
BUILD_BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
BUILD_COMMIT := ${shell git rev-parse HEAD}
BUILD_TIME := ${shell date '+%Y-%m-%d %H:%M:%S'}
BUILD_GO_VERSION := $(shell go version | grep -o  'go[0-9].[0-9].*')
VERSION_PATH := "github.com/infraboard/mcube/v2/ioc/config/application"
OUTPUT_NAME := "shipdeck-server"
MAIN_FILE ?= ./server

.PHONY: all dep lint vet test test-coverage build clean deps-up deps-down deps-ps check-env apisix-up apisix-down apisix-prod-up apisix-prod-down apisix-k8s-up apisix-k8s-down test-apisix test-apisix-integration test-traffic-integration test-gateway-metrics-integration

all: build

dep: ## Get the dependencies
	@$(GOWORK_ENV) go mod tidy && $(GOWORK_ENV) go mod verify

lint: ## Lint Golang files
	@golint -set_exit_status ${PKG_LIST}

vet: ## Run go vet
	@$(GOWORK_ENV) go vet ${PKG_LIST}

init: ## Init the project
	@$(GOWORK_ENV) go run ./server init -f server/etc/application.toml

DEV_COMPOSE := docs/docker-compose.yml
DEV_COMPOSE_PROJECT := shipdeck-deps

deps-up: ## Recreate local debug deps (MySQL/Redis/NATS/Vault/MinIO/Registry) and wait until healthy
	@./docs/dev-up.sh

deps-down: ## Stop local debug deps (keep volumes)
	docker compose -p ${DEV_COMPOSE_PROJECT} -f ${DEV_COMPOSE} down

deps-ps: ## Show local debug deps status
	docker compose -p ${DEV_COMPOSE_PROJECT} -f ${DEV_COMPOSE} ps

check-env: ## Check local dev environment readiness (deps / APISIX / app / whitelist chain)
	@./server/scripts/dev-env-check.sh

run-server: ## Run ShipDeck Server
	@$(GOWORK_ENV) go run ./server start -f server/etc/application.toml

run-agent: ## Run ShipDeck Agent
	@$(GOWORK_ENV) go run ./agent start -f agent/etc/application.toml

smoke-agent-dispatch: ## HTTP smoke: Agent 调度面 + debug_task(docker_runner)
	./server/scripts/agent-dispatch-smoke.sh

run-proxy: ## Run ShipDeck Proxy
	@$(GOWORK_ENV) go run ./proxy start -f proxy/etc/application.toml

run-web: ## Run ShipDeck Web
	@cd web && { [ -d node_modules ] || npm install; } && npm run dev

build-mcp: ## Build shipdeck-mcp (stdio MCP for IDE)
	@mkdir -p dist
	@$(GOWORK_ENV) go build -o dist/shipdeck-mcp ./server/ai/mcp/cmd/shipdeck-mcp
	@cp -f dist/shipdeck-mcp dist/shipdeck-mcp-$$(go env GOOS)-$$(go env GOARCH) 2>/dev/null || true
	@echo "built dist/shipdeck-mcp (and arch-suffixed copy when possible)"

build: dep ## Build the binary file
	@$(GOWORK_ENV) go build -a -o dist/${OUTPUT_NAME} -ldflags "-s -w" -ldflags "-X '${VERSION_PATH}.GIT_BRANCH=${BUILD_BRANCH}' -X '${VERSION_PATH}.GIT_COMMIT=${BUILD_COMMIT}' -X '${VERSION_PATH}.BUILD_TIME=${BUILD_TIME}' -X '${VERSION_PATH}.GO_VERSION=${BUILD_GO_VERSION}' -X '${VERSION_PATH}.GIT_TAG=${GIT_TAG}'" ${MAIN_FILE}

linux: dep ## Build the linux binary file
	@$(GOWORK_ENV) GOOS=linux GOARCH=amd64 go build -a -o dist/${OUTPUT_NAME} -ldflags "-s -w" -ldflags "-X '${VERSION_PATH}.GIT_BRANCH=${BUILD_BRANCH}' -X '${VERSION_PATH}.GIT_COMMIT=${BUILD_COMMIT}' -X '${VERSION_PATH}.BUILD_TIME=${BUILD_TIME}' -X '${VERSION_PATH}.GO_VERSION=${BUILD_GO_VERSION}' -X '${VERSION_PATH}.GIT_TAG=${GIT_TAG}'" ${MAIN_FILE}

image: dep ## Build the docker image
	@docker build -t ${IMAGE_VERSION} -f Dockerfile .

test: ## Run unittests
	@$(GOWORK_ENV) go test -short ${PKG_LIST}

test-secret-lifecycle: ## Secret lifecycle notify acceptance unit tests (§11)
	$(GOWORK_ENV) go test ./server/flow/secret -run 'TestAcceptance|TestEffective|TestExpiry|TestValidate|TestUpcoming|TestNotifyPreview' -count=1

smoke-secret-lifecycle: ## HTTP smoke: lifecycle preview/stats/scan + webhook fail (#7)
	./server/scripts/secret-lifecycle-smoke.sh

smoke-platform-scope: ## HTTP smoke: platform shelf / Fork / Sync dry_run / frozen guard / provision CI
	./server/scripts/platform-scope-smoke.sh

migrate-job-images-acr: ## Rewrite imported Job runner images to Aliyun ACR (DRY_RUN=1 to preview)
	./server/scripts/job-images-to-acr.sh

migrate-job-evidence-env-id: ## Add environment_id input_param to imported evidence Jobs (DRY_RUN=1 to preview)
	./server/scripts/job-evidence-env-id.sh

test-coverage: ## Run tests with coverage
	@$(GOWORK_ENV) go test -short -coverprofile cover.out -covermode=atomic ${PKG_LIST} 
	@cat cover.out >> coverage.txt

APISIX_COMPOSE := server/pkg/apisix/testdata/docker-compose.yml
# 国内默认 APISIX 走 DaoCloud；etcd 用 Hub 名（本机已有则不再 pull）
APISIX_IMAGE ?= docker.m.daocloud.io/apache/apisix:3.18.0-debian
APISIX_ETCD_IMAGE ?= bitnamilegacy/etcd:3.5.11

apisix-up: ## Start local APISIX Admin API (:9180) + metrics (:9091)
	@docker image inspect $(APISIX_IMAGE) >/dev/null 2>&1 || { \
		echo "missing $(APISIX_IMAGE); pulling via DaoCloud host-side (Docker Desktop proxy 会卡死 docker pull)"; \
		./server/scripts/docker-pull-daocloud.sh apache/apisix:3.18.0-debian; \
	}
	APISIX_IMAGE=$(APISIX_IMAGE) APISIX_ETCD_IMAGE=$(APISIX_ETCD_IMAGE) docker compose -f ${APISIX_COMPOSE} up -d --pull never

apisix-down: ## Stop local APISIX
	docker compose -f ${APISIX_COMPOSE} down -v

APISIX_PROD_COMPOSE := server/pkg/apisix/testdata/docker-compose-prod.yml

apisix-prod-up: ## Start the prod-environment APISIX (Admin :19180, dataplane :19080) with current plugins mounted
	@docker image inspect $(APISIX_IMAGE) >/dev/null 2>&1 || { \
		echo "missing $(APISIX_IMAGE); pulling via DaoCloud host-side"; \
		./server/scripts/docker-pull-daocloud.sh apache/apisix:3.18.0-debian; \
	}
	APISIX_IMAGE=$(APISIX_IMAGE) APISIX_ETCD_IMAGE=$(APISIX_ETCD_IMAGE) \
		docker compose -p apisix-prod -f ${APISIX_PROD_COMPOSE} up -d --pull never

apisix-prod-down: ## Stop the prod-environment APISIX
	docker compose -p apisix-prod -f ${APISIX_PROD_COMPOSE} down

# 集群内网关（贴近生产形态：上游走 ClusterIP / Service DNS，业务零 NodePort）
# 方案与迁移步骤见 docs/APISIX_K8S_MIGRATION.md
APISIX_K8S_SCRIPT := server/scripts/apisix-k8s-up.sh
INSTANCE ?= prod

apisix-k8s-up: ## Start the in-cluster APISIX+etcd and host port-forwards (INSTANCE=prod|e2e)
	@./${APISIX_K8S_SCRIPT} up ${INSTANCE}

apisix-k8s-down: ## Stop the in-cluster APISIX+etcd (INSTANCE=prod|e2e)
	@./${APISIX_K8S_SCRIPT} down ${INSTANCE}

test-apisix: ## Unit-test APISIX Admin client (no Docker)
	$(GOWORK_ENV) go test ./server/pkg/apisix -count=1

test-apisix-integration: ## Integration-test APISIX client (needs make apisix-up)
	$(GOWORK_ENV) go test -tags=integration ./server/pkg/apisix -count=1 -timeout 120s

test-traffic-integration: ## Integration-test traffic APISIX adapter (needs make apisix-up)
	$(GOWORK_ENV) go test -tags=integration ./server/mdeploy/traffic -count=1 -timeout 120s

test-gateway-metrics-integration: ## Integration-test gateway metrics scrape (needs make apisix-up)
	$(GOWORK_ENV) go test -tags=integration ./server/mdeploy/gateway -count=1 -timeout 60s -run TestFetchGatewayMetrics_LocalAPISIXScrape

smoke-apisix-gateway: ## HTTP smoke: register/probe gateway against local APISIX (needs devops-server + apisix-dev-up)
	./server/scripts/apisix-gateway-smoke.sh

smoke-apisix-traffic: ## HTTP smoke: switch/observe via gateway facility (needs devops-server + gateway smoke)
	./server/scripts/apisix-traffic-smoke.sh

smoke-apisix-session-gray: ## HTTP smoke: gray release session whitelist/switch/complete (needs gateway)
	./server/scripts/apisix-session-gray-smoke.sh

smoke-apisix-session-canary: ## HTTP smoke: canary promote 20%/0% + observe (needs gateway)
	./server/scripts/apisix-session-canary-smoke.sh

smoke-apisix-session-bluegreen: ## HTTP smoke: blue_green switch + is_active + observe (needs gateway)
	./server/scripts/apisix-session-bluegreen-smoke.sh

smoke-apisix-session-visibility: ## HTTP smoke: completed session still returns traffic_ops + unit_snapshots
	./server/scripts/apisix-session-visibility-smoke.sh

smoke-apisix-session-visibility-deploy: ## HTTP smoke: session deploy.roll + traffic ops hydrate on Describe
	./server/scripts/apisix-session-visibility-deploy-smoke.sh

smoke-apisix-release-program: ## HTTP smoke: release_program entry tag sync/complete via gateway (needs gateway)
	./server/scripts/apisix-release-program-smoke.sh

smoke-apisix-apprelease-program: ## HTTP smoke: application_release open-execution full_link → gateway → C4 verified
	./server/scripts/apisix-apprelease-program-smoke.sh

smoke-deploy-unit-lane: ## HTTP smoke: DeployUnit single + blue_green/multi_slot lane_integrity
	./server/scripts/deploy-unit-lane-smoke.sh

smoke-mdeploy-mainstream: ## Full HTTP smoke: gateway→unit→sessions→visibility→program/apprelease
	./server/scripts/mdeploy-mainstream-smoke.sh

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
