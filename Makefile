PREFIX ?= /usr/local

build:
	go build -o ccm .

install: build
	install -m 755 ccm $(PREFIX)/bin/ccm

uninstall:
	rm -f $(PREFIX)/bin/ccm

clean:
	rm -f ccm

.PHONY: build install uninstall clean
