VERSION  := 1.0.0
BUILD_DIR := .build/bin
SELECT   := $(BUILD_DIR)/shellport-select
WATCH    := $(BUILD_DIR)/ssh-watch
MCP      := $(BUILD_DIR)/shellport-mcp-server
LDFLAGS  := -ldflags="-s -w"

.PHONY: all build install clean

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(SELECT) ./cmd/select
	go build $(LDFLAGS) -o $(WATCH)  ./cmd/ssh-watch
	go build $(LDFLAGS) -o $(MCP)    ./cmd/mcp-server
	@echo "  ✓ Built 3 binaries"

install: build
	@mkdir -p ~/.local/share/shellport/bin
	@mkdir -p ~/.local/share/shellport/lib/core
	@mkdir -p ~/.local/bin
	@cp sshm                 ~/.local/share/shellport/shellport
	@cp $(SELECT)            ~/.local/share/shellport/bin/shellport-select
	@cp $(WATCH)             ~/.local/share/shellport/bin/ssh-watch
	@cp $(MCP)               ~/.local/share/shellport/bin/shellport-mcp-server
	@cp bin/add.sh           ~/.local/share/shellport/bin/add.sh
	@cp bin/ls.sh            ~/.local/share/shellport/bin/ls.sh
	@cp bin/show.sh          ~/.local/share/shellport/bin/show.sh
	@cp bin/edit.sh          ~/.local/share/shellport/bin/edit.sh
	@cp bin/rm.sh            ~/.local/share/shellport/bin/rm.sh
	@cp lib/core/base.sh     ~/.local/share/shellport/lib/core/base.sh
	@cp lib/core/store.sh    ~/.local/share/shellport/lib/core/store.sh
	@cp lib/core/ui.sh       ~/.local/share/shellport/lib/core/ui.sh
	@chmod +x ~/.local/share/shellport/shellport
	@ln -sf ~/.local/share/shellport/shellport ~/.local/bin/shellport
	@ln -sf ~/.local/share/shellport/bin/ssh-watch ~/.local/bin/ssh-watch
	@echo "  ✓ Installed to ~/.local/share/shellport"
	@echo "  ✓ Linked shellport → ~/.local/bin/shellport"
	@echo ""
	@echo "  Add to ~/.zshrc if needed:"
	@echo "    export PATH=\"$$HOME/.local/bin:$$PATH\""

clean:
	rm -rf .build
