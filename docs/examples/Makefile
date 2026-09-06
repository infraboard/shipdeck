REGISTRY ?= registry.cn-hangzhou.aliyuncs.com/godev
TAG ?= v1.0.0
NAMES := demo-shop-web demo-shop-api demo-order demo-payment demo-inventory demo-gateway demo-worker

.PHONY: build push build-all push-all run list

list:
	@echo $(NAMES)

build:
	@test -n "$(NAME)" || (echo "用法: make build NAME=demo-order TAG=$(TAG)"; exit 1)
	docker build -t $(REGISTRY)/$(NAME):$(TAG) --build-arg VERSION=$(TAG) ./$(NAME)

push:
	@test -n "$(NAME)" || (echo "用法: make push NAME=demo-order TAG=$(TAG)"; exit 1)
	docker push $(REGISTRY)/$(NAME):$(TAG)

build-all:
	@for n in $(NAMES); do \
	  echo "==> build $$n:$(TAG)"; \
	  docker build -t $(REGISTRY)/$$n:$(TAG) --build-arg VERSION=$(TAG) ./$$n || exit 1; \
	done

push-all:
	@for n in $(NAMES); do \
	  echo "==> push $$n:$(TAG)"; \
	  docker push $(REGISTRY)/$$n:$(TAG) || exit 1; \
	done

run:
	@test -n "$(NAME)" || (echo "用法: make run NAME=demo-order"; exit 1)
	cd $(NAME) && VERSION=$(TAG) go run .
