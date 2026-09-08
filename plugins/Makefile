# 全量插件镜像：统一打到阿里云 ACR 并推送
#   cd plugins && make push-all
#
# 镜像规范：
#   registry.cn-hangzhou.aliyuncs.com/infraboard/plugin_<name>:latest

DOCKER   ?= docker
REGISTRY ?= registry.cn-hangzhou.aliyuncs.com/infraboard
TAG      ?= latest
BUILD    = $(DOCKER) build --pull=false
ifneq ($(strip $(PLATFORM)),)
BUILD    = $(DOCKER) build --platform $(PLATFORM) --pull=false
endif

img = $(REGISTRY)/plugin_$(1):$(TAG)

.PHONY: help push-all build-misc push-misc push-artifact-evidence

help:
	@echo "Targets: push-all push-artifact-evidence push-misc"
	@echo "REGISTRY=$(REGISTRY) TAG=$(TAG)"

# artifact_evidence（24 个）
push-artifact-evidence:
	$(MAKE) -C artifact_evidence push-all REGISTRY=$(REGISTRY) TAG=$(TAG) DOCKER=$(DOCKER)

build-misc:
	$(BUILD) -f debug_task/Dockerfile -t $(call img,debug_task) debug_task
	$(BUILD) -f stateful_demo/Dockerfile -t $(call img,stateful_demo) stateful_demo
	$(BUILD) -f git/git_clone/Dockerfile -t $(call img,git_clone) git
	$(BUILD) -f container/image_build/Dockerfile -t $(call img,image_build) container
	$(BUILD) -f container/image_push/Dockerfile -t $(call img,image_push) container
	$(BUILD) -f mdeploy/release_session_open/Dockerfile -t $(call img,release_session_open) mdeploy
	$(BUILD) -f mdeploy/release_program_open/Dockerfile -t $(call img,release_program_open) mdeploy
	$(BUILD) -f mdeploy/service_deploy_roll/Dockerfile -t $(call img,service_deploy_roll) mdeploy
	$(BUILD) -f tencent_sync/lighthouse/Dockerfile -t $(call img,tencent_lighthouse_sync) tencent_sync/lighthouse

push-misc: build-misc
	@for n in debug_task stateful_demo git_clone image_build image_push \
	  release_session_open release_program_open service_deploy_roll tencent_lighthouse_sync; do \
	  echo "==> push $$n"; \
	  $(DOCKER) push $(REGISTRY)/plugin_$$n:$(TAG); \
	done

push-all: push-artifact-evidence push-misc
	@echo "all plugin images pushed to $(REGISTRY)/plugin_*:$(TAG)"
