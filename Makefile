GOARCH ?= arm64
FUNTIONS := $(notdir $(wildcard cmd/*))

.PHONY: build build-one clean

build:
	@for f in $(FUNTIONS); do $(MAKE) --no-print-directory build-one FN=$$f || exit 1; done
	@echo "zips in /dist"

build-one:
	@test -n "$(FN)" || (echo "Use: make build-one FN=<cmd folder>"; exit 1)
	@test -d cmd/$(FN) || (echo "cmd/$(FN) not exists"; exit 1)
	@echo "-> $(FN)"
	@mkdir -p dist/$(FN)
	@GOOS=linux GOARCH=$(GOARCH) CGO_ENABLED=0 go build -tags lambda.norpc -o dist/$(FN)/bootstrap ./cmd/$(FN)
	@rm -f dist/$(FN).zip
	@cd dist/$(FN) && zip -q ../$(FN).zip bootstrap

clean:
	rm -rf dist
