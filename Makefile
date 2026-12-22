# vy-eAngel — desktop pet (Go/Ebitengine) + browser extension (TypeScript MV3)

VYSPEC := python ../../../IDEs/skills/vy-spec/scripts/check.py
# The asdf shim can silently drop GOOS/GOARCH inside sandboxed shells, which
# makes cross-builds produce host-platform binaries with foreign filenames.
# Resolve the real toolchain when available and always verify artifact formats.
GO ?= $(shell ls ~/.asdf/installs/golang/*/go/bin/go 2>/dev/null | tail -1)
ifeq ($(GO),)
GO := go
endif

.PHONY: all build build-windows windows-check test vet race run clean ext-build ext-test ext-typecheck spec check verify install

all: build ext-build

## Go desktop pet

build: ## compila o binário do desktop pet em bin/vy-eangel
	go build -o bin/vy-eangel .

build-windows: ## INT-R14: compila o executável Windows amd64 e empacota em zip
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 $(GO) build -o bin/vy-eangel-windows-amd64.exe .
	@file bin/vy-eangel-windows-amd64.exe | grep -q 'PE32+ executable' || { echo "ERRO: artifact is not a Windows PE32+ binary (cross-compile env lost)"; exit 1; }
	cd bin && zip -q -j vy-eangel-windows-amd64.zip vy-eangel-windows-amd64.exe

test: ## testes Go
	go test -count=1 ./...

race: ## testes Go com race detector
	go test -race ./...

vet: ## go vet
	go vet ./...

run: build ## roda o pet no host (necessário fora do sandbox flatpak)
	@# o shell do host herda soft limit de 1024 fds, insuficiente para o
	@# inotify de gamepads do Ebitengine — elevar até o hard limit antes de executar
	flatpak-spawn --host --directory="$(CURDIR)" sh -c 'ulimit -Sn 65536 2>/dev/null || true; exec ./bin/vy-eangel' 

panel-build: ## regenera o HTML do painel web com Tailwind compilado (WEB-R09: CSS embutido, sem CDN)
	cd internal/webpanel/panelsrc && npx tailwindcss -c tailwind.config.js -i input.css -o panel.min.css --minify
	python3 -c "css=open('internal/webpanel/panelsrc/panel.min.css').read();src=open('internal/webpanel/panelsrc/index.src.html').read();open('internal/webpanel/assets/index.html','w').write(src.replace('/*TAILWIND*/',css))"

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
	GOOS=windows $(GO) vet ./...
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 $(GO) build -o /tmp/vy-eangel-check.exe .
	@file /tmp/vy-eangel-check.exe | grep -q 'PE32+ executable' || { echo "ERRO: windows-check artifact is not a PE32+ binary"; exit 1; }
	rm -f /tmp/vy-eangel-check.exe

clean: ## remove artefatos de build
	rm -rf bin/vy-eangel webextension/dist
