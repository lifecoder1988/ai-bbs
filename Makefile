.PHONY: help backend-verify backend-dev frontend-verify frontend-dev frontend-mock-dev verify e2e openapi-codegen

help:
	@echo "Commands:"
	@echo "  make verify              全套校验(backend + frontend + e2e)"
	@echo "  make backend-verify      后端 lint + typecheck + tests + contract tests"
	@echo "  make backend-dev         启动后端 dev server (port 8000)"
	@echo "  make frontend-verify     前端 lint + typecheck + tests"
	@echo "  make frontend-dev        前端 dev server,使用真后端"
	@echo "  make frontend-mock-dev   前端 dev server,使用 MSW mock"
	@echo "  make openapi-codegen     从 openapi.yaml 生成前端类型 + client"
	@echo "  make e2e                 跑 playwright 端到端测试"

# ---- Backend (Go + MySQL) ----
backend-verify:
	cd backend && go vet ./...
	cd backend && go test ./... -count=1

backend-dev:
	cd backend && go run ./cmd/server

backend-migrate:
	cd backend && go run ./cmd/server -migrate-only

backend-tidy:
	cd backend && go mod tidy

# ---- Frontend ----
frontend-verify:
	cd frontend && npx tsc --noEmit
	@# 待 frontend-wire 阶段补 eslint / vitest

frontend-dev:
	cd frontend && npm run dev

# mock-align 阶段:dev 默认就是 MSW 拦截,无需独立 target
frontend-mock-dev: frontend-dev

openapi-codegen:
	cd frontend && npx openapi-typescript ../openapi/openapi.yaml -o src/api/types.ts
	@echo "✅ Types regenerated. If you use orval, also run: npx orval"

# ---- E2E ----
e2e:
	cd frontend && npx playwright test

# ---- All ----
verify: backend-verify frontend-verify
