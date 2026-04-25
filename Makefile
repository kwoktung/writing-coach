BIN := coach
DIST := dist
INSTALL_DIR := $(HOME)/.local/bin

.PHONY: build install uninstall clean vet

build:
	mkdir -p $(DIST)
	go build -o $(DIST)/$(BIN) .

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(DIST)/$(BIN) $(INSTALL_DIR)/$(BIN)

uninstall:
	rm -f $(INSTALL_DIR)/$(BIN)

clean:
	rm -rf $(DIST)

vet:
	go vet ./...
