BACKEND_DIR := backend
ENGINE_DIR := packages/webgl-exercise-engine
WASM_DIR := packages/pose-wasm
MOBILE_DIR := apps/mobile

.PHONY: help api api-test webgl wasm flutter-ci ci

help:
	@printf "Available targets:\n"
	@printf "  make api        Run the Go API\n"
	@printf "  make api-test   Run backend tests\n"
	@printf "  make webgl      Build the WebGL exercise engine\n"
	@printf "  make wasm       Build the AssemblyScript pose module\n"
	@printf "  make flutter-ci Run Flutter analyze/test\n"

api:
	cd $(BACKEND_DIR) && go run ./cmd/api

api-test:
	cd $(BACKEND_DIR) && go test ./...

webgl:
	cd $(ENGINE_DIR) && npm install && npm run build

wasm:
	cd $(WASM_DIR) && npm install && npm run build

flutter-ci:
	cd $(MOBILE_DIR) && flutter pub get && flutter analyze && flutter test

ci: api-test webgl wasm flutter-ci
