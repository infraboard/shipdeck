PKG := "shipdeck"
MOD_DIR := $(shell go env GOPATH)/pkg/mod
PKG_LIST := $(shell go list ${PKG}/... | grep -v /vendor/ | grep -v redis)
GO_FILES := $(shell find . -name '*.go' | grep -v /vendor/ | grep -v _test.go)

GIT_TAG := $(shell git describe --tags --exact-match 2>/dev/null || echo "UnTag")
BUILD_BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
BUILD_COMMIT := ${shell git rev-parse HEAD}
BUILD_TIME := ${shell date '+%Y-%m-%d %H:%M:%S'}
BUILD_GO_VERSION := $(shell go version | grep -o  'go[0-9].[0-9].*')
VERSION_PATH := "github.com/infraboard/mcube/v2/ioc/config/application"
OUTPUT_NAME := "devops-server"
MAIN_FILE ?= ./server

.PHONY: all dep lint vet test test-coverage build clean apisix-up apisix-down test-apisix test-apisix-integration test-traffic-integration test-gateway-metrics-integration

all: build

dep: ## Get the dependencies
	@go mod tidy && go mod verify

lint: ## Lint Golang files
	@golint -set_exit_status ${PKG_LIST}

vet: ## Run go vet
	@go vet ${PKG_LIST}

init: ## Init the project
	@go run server/main.go init -f server/etc/application.toml

run-server: ## Run DevOps Server
	@go run server/main.go start -f server/etc/application.toml

run-agent: ## Run DevOps Agent
	@go run agent/main.go start -f agent/etc/application.toml

smoke-agent-dispatch: ## HTTP smoke: Agent 调度面 + debug_task(docker_runner)
	./server/scripts/agent-dispatch-smoke.sh

run-proxy: ## Run DevOps Proxy
	@go run proxy/main.go start -f proxy/etc/application.toml

run-web: ## Run DevOps Web
	@cd web && npm run dev

build: dep ## Build the binary file
	@go build -a -o dist/${OUTPUT_NAME} -ldflags "-s -w" -ldflags "-X '${VERSION_PATH}.GIT_BRANCH=${BUILD_BRANCH}' -X '${VERSION_PATH}.GIT_COMMIT=${BUILD_COMMIT}' -X '${VERSION_PATH}.BUILD_TIME=${BUILD_TIME}' -X '${VERSION_PATH}.GO_VERSION=${BUILD_GO_VERSION}' -X '${VERSION_PATH}.GIT_TAG=${GIT_TAG}'" ${MAIN_FILE}

linux: dep ## Build the linux binary file
	@GOOS=linux GOARCH=amd64 go build -a -o dist/${OUTPUT_NAME} -ldflags "-s -w" -ldflags "-X '${VERSION_PATH}.GIT_BRANCH=${BUILD_BRANCH}' -X '${VERSION_PATH}.GIT_COMMIT=${BUILD_COMMIT}' -X '${VERSION_PATH}.BUILD_TIME=${BUILD_TIME}' -X '${VERSION_PATH}.GO_VERSION=${BUILD_GO_VERSION}' -X '${VERSION_PATH}.GIT_TAG=${GIT_TAG}'" ${MAIN_FILE}

image: dep ## Build the docker image
	@docker build -t ${IMAGE_VERSION} -f Dockerfile .

test: ## Run unittests
	@go test -short ${PKG_LIST}

test-secret-lifecycle: ## Secret lifecycle notify acceptance unit tests (§11)
	go test ./server/flow/secret -run 'TestAcceptance|TestEffective|TestExpiry|TestValidate|TestUpcoming|TestNotifyPreview' -count=1

smoke-secret-lifecycle: ## HTTP smoke: lifecycle preview/stats/scan + webhook fail (#7)
	./server/scripts/secret-lifecycle-smoke.sh

test-coverage: ## Run tests with coverage
	@go test -short -coverprofile cover.out -covermode=atomic ${PKG_LIST} 
	@cat cover.out >> coverage.txt

APISIX_COMPOSE := server/pkg/apisix/testdata/docker-compose.yml

apisix-up: ## Start local APISIX Admin API (:9180) + metrics (:9091)
	docker compose -f ${APISIX_COMPOSE} up -d

apisix-down: ## Stop local APISIX
	docker compose -f ${APISIX_COMPOSE} down -v

test-apisix: ## Unit-test APISIX Admin client (no Docker)
	go test ./server/pkg/apisix -count=1

test-apisix-integration: ## Integration-test APISIX client (needs make apisix-up)
	go test -tags=integration ./server/pkg/apisix -count=1 -timeout 120s

test-traffic-integration: ## Integration-test traffic APISIX adapter (needs make apisix-up)
	go test -tags=integration ./server/mdeploy/traffic -count=1 -timeout 120s

test-gateway-metrics-integration: ## Integration-test gateway metrics scrape (needs make apisix-up)
	go test -tags=integration ./server/mdeploy/gateway -count=1 -timeout 60s -run TestFetchGatewayMetrics_LocalAPISIXScrape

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
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
