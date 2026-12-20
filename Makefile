.PHONY: lint goimports logs up down restart build up-build swag init hooks fmt-check install-lint install-goimports install-swag clean

GOBIN := $(shell go env GOPATH)/bin
DOCKER_COMPOSE := docker-compose
LINT_VERSION := 2.16.0
SWAG_VERSION := v1.16.6
GOIMPORTS_VERSION := v0.40.0

# 代码质量
lint:
	@which $(GOBIN)/golangci-lint > /dev/null || (echo "golangci-lint 未安装，运行 'make install-lint'" && exit 1)
	$(GOBIN)/golangci-lint run

goimports:
	@which $(GOBIN)/goimports > /dev/null || (echo "goimports 未安装，运行 'make install-goimports'" && exit 1)
	$(GOBIN)/goimports -w .

# Docker 命令
logs:
	$(DOCKER_COMPOSE) logs -f

up:
	$(DOCKER_COMPOSE) up -d

down:
	$(DOCKER_COMPOSE) down

restart: down clean up-build

# 构建命令
build:
	@echo "编译 Linux 可执行文件..."
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags '-extldflags "-static" -s -w' -o bin/main ./cmd/api

up-build:
	$(DOCKER_COMPOSE) up --build -d

# Swagger 文档工具
swag:
	@which $(GOBIN)/swag > /dev/null || (echo "swag 未安装，运行 'make install-swag'" && exit 1)
	$(GOBIN)/swag init -g cmd/api/main.go --parseDependency --parseInternal

# 安装依赖、开发工具，并启用 Git hooks。已完成的步骤会跳过。
init:
	@if go list -mod=readonly ./... >/dev/null 2>&1; then \
		echo "Go 依赖已就绪，跳过下载"; \
	else \
		go mod download; \
	fi
	$(MAKE) install-lint
	$(MAKE) install-goimports
	$(MAKE) install-swag
	$(MAKE) hooks

hooks:
	@chmod +x .githooks/pre-commit .githooks/commit-msg
	@if [ "$$(git config --get core.hooksPath)" = ".githooks" ]; then \
		echo "Git hooks 已启用，跳过"; \
	else \
		git config core.hooksPath .githooks; \
		echo "已启用 Git hooks"; \
	fi

# 检查格式，不改写文件。供 pre-commit 使用。
fmt-check:
	@files="$$(find . -name '*.go' -not -path './vendor/*')"; \
	unformatted="$$(gofmt -l $$files)"; \
	if [ -n "$$unformatted" ]; then \
		echo "以下文件未通过 gofmt，请运行 gofmt -w 或 make goimports:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	@which $(GOBIN)/goimports > /dev/null || (echo "goimports 未安装，运行 'make install-goimports'" && exit 1)
	@unformatted="$$($(GOBIN)/goimports -l $$files)"; \
	if [ -n "$$unformatted" ]; then \
		echo "以下文件未通过 goimports，请运行 make goimports:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

install-lint:
	@if [ -x "$(GOBIN)/golangci-lint" ] && "$(GOBIN)/golangci-lint" version 2>/dev/null | grep -q "version $(LINT_VERSION)"; then \
		echo "golangci-lint v$(LINT_VERSION) 已安装，跳过"; \
	else \
		curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(GOBIN) v$(LINT_VERSION); \
	fi

install-goimports:
	@if [ -x "$(GOBIN)/goimports" ] && go version -m "$(GOBIN)/goimports" 2>/dev/null | grep -q "golang.org/x/tools[[:space:]]$(GOIMPORTS_VERSION)"; then \
		echo "goimports $(GOIMPORTS_VERSION) 已安装，跳过"; \
	else \
		go install golang.org/x/tools/cmd/goimports@$(GOIMPORTS_VERSION); \
	fi

install-swag:
	@if [ -x "$(GOBIN)/swag" ] && go version -m "$(GOBIN)/swag" 2>/dev/null | grep -q "github.com/swaggo/swag[[:space:]]$(SWAG_VERSION)"; then \
		echo "swag $(SWAG_VERSION) 已安装，跳过"; \
	else \
		go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION); \
	fi

clean:
	$(DOCKER_COMPOSE) down -v --remove-orphans
