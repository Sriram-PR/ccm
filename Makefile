PREFIX  ?= /usr/local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS  = -s -w -X github.com/Sriram-PR/ccm/internal/config.Version=$(VERSION) -X github.com/Sriram-PR/ccm/internal/config.Commit=$(COMMIT)

build:
	go build -ldflags "$(LDFLAGS)" -o ccm .

install: build
	install -m 755 ccm $(PREFIX)/bin/ccm

uninstall:
	rm -f $(PREFIX)/bin/ccm

clean:
	rm -f ccm
	rm -rf dist/

.PHONY: build install uninstall clean
