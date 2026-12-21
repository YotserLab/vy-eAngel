# vy-eAngel — desktop pet (Go/Ebitengine) + browser extension (TypeScript MV3)

VYSPEC := python ../../../IDEs/skills/vy-spec/scripts/check.py

.PHONY: all build build-windows windows-check test vet race run clean ext-build ext-test ext-typecheck spec check verify install

all: build ext-build

## Go desktop pet

build: ## compila o binário do desktop pet em bin/vy-eangel
	go build -o bin/vy-eangel .

build-windows: ## INT-R14: compila o executável Windows amd64 e empacota em zip
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/vy-eangel-windows-amd64.exe .
	cd bin && zip -q -j vy-eangel-windows-amd64.zip vy-eangel-windows-amd64.exe

test: ## testes Go
	go test -count=1 ./...

race: ## testes Go com race detector
	go test -race ./...

vet: ## go vet
	go vet ./...

run: build ## roda o pet no host (necessário fora do sandbox flatpak)
	flatpak-spawn --host --directory="$(CURDIR)" ./bin/vy-eangel

## Browser extension (webextension/)

ext-build: ## build da extensão Chrome+Firefox em webextension/dist
	cd webextension && npm run build

ext-test: ## testes vitest da extensão
	cd webextension && npm test

ext-typecheck: ## typecheck strict da extensão
	cd webextension && npm run typecheck

## vy-spec gates

spec: ## gate do plano vy-spec
	$(VYSPEC) check --plan

check: ## trace + validate-code strict
	$(VYSPEC) trace --strict
	$(VYSPEC) validate-code --strict

verify: vet test race ext-typecheck ext-test ext-build spec check windows-check ## verificação completa antes de commit

windows-check: ## compila e vet o alvo Windows
	GOOS=windows go vet ./...
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/vy-eangel-check.exe . && rm -f /tmp/vy-eangel-check.exe

clean: ## remove artefatos de build
	rm -rf bin/vy-eangel webextension/dist
