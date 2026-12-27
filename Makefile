NAME := rtsptowebrtc
VERSION ?= dev
LDFLAGS := -s -w
DIST ?= dist
# Release targets: GOOS/GOARCH[/GOARM or GOMIPS].
PLATFORMS ?= \
	linux/amd64 linux/386 linux/arm64 linux/arm/6 linux/arm/7 \
	linux/riscv64 linux/loong64 linux/ppc64le linux/s390x \
	linux/mips/softfloat linux/mipsle/softfloat linux/mips64 linux/mips64le \
	windows/amd64 windows/386 windows/arm64 \
	darwin/amd64 darwin/arm64 \
	freebsd/amd64 freebsd/386 freebsd/arm64 freebsd/arm/7 \
	openbsd/amd64 openbsd/arm64 netbsd/amd64 netbsd/arm64

.PHONY: dist
dist: ## release archives for every platform and SHA256SUMS in dist/
	@mkdir -p "$(DIST)"
	@set -e; for p in $(PLATFORMS); do \
		os=$${p%%/*}; rest=$${p#*/}; arch=$${rest%%/*}; opt=; \
		case $$rest in */*) opt=$${rest#*/};; esac; \
		goarm=; gomips=; suffix=; \
		case $$arch in arm) goarm=$$opt; suffix=v$$opt;; mips|mipsle) gomips=$$opt;; esac; \
		ext=; [ $$os = windows ] && ext=.exe; \
		dir=$(NAME)_$(VERSION)_$${os}_$${arch}$${suffix}; \
		echo "  $$dir"; \
		mkdir -p $(DIST)/$$dir; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch GOARM=$$goarm GOMIPS=$$gomips \
			go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/$$dir/$(NAME)$$ext .; \
		cp config.json README.md LICENSE $(DIST)/$$dir/; \
		if [ $$os = windows ]; then (cd $(DIST) && zip -qr $$dir.zip $$dir); \
		else tar -C $(DIST) -czf $(DIST)/$$dir.tar.gz $$dir; fi; \
		rm -rf $(DIST)/$$dir; \
	done
	@cd $(DIST) && if command -v sha256sum >/dev/null; then sha256sum *.tar.gz *.zip; else shasum -a 256 *.tar.gz *.zip; fi > SHA256SUMS
	@echo "$(DIST)/: $$(ls $(DIST) | wc -l | tr -d ' ') files"
