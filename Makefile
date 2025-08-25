# ==== Config ====
BIN           := zksnark-vote
MAIN          := ./cmd
OUTDIR        := bin
PKG           := ./...

# Build metadata
GIT_COMMIT    := $(shell git rev-parse --short HEAD 2>/dev/null || echo "nogit")
BUILD_TIME    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Debug/Tags (use: make build DEBUG=1)
DEBUG         ?= 0
TAGS          :=
ifeq ($(DEBUG),1)
TAGS          := debug
endif

# LDFLAGS example (wire these to variables in your code if you want)
LDFLAGS       := -X 'main.gitCommit=$(GIT_COMMIT)' -X 'main.buildTime=$(BUILD_TIME)'

# Common flags
GOFLAGS       :=
BUILDFLAGS    := $(if $(TAGS),-tags $(TAGS),) -ldflags "$(LDFLAGS)"

# Default directories / inputs for your commands (override when invoking make)
NVOTERS       ?= 8
PUBLIC_DIR    ?= data/public
SECRET_DIR    ?= data/secret
DIR           ?= data/public
SECRET_FILE   ?= data/secret/voter.json
VOTE_OPTION   ?= 0
PROOF_OUT_DIR ?= data/proof
PROOF_FILE    ?= data/proof/proof.json

# ==== Phony targets ====
.PHONY: all help build rebuild clean run install tidy \
        init keygen prove verify

all: build

help:
	@echo "Targets:"
	@echo "  build            Build $(BIN) -> $(OUTDIR)/$(BIN)"
	@echo "  rebuild          Clean then build"
	@echo "  run ARGS=...     Run 'go run' with ARGS (e.g. ARGS=\"verify --proof-file ...\")"
	@echo "  install          go install to GOPATH/bin (respects TAGS/DEBUG)"
	@echo "  tidy             go mod tidy"
	@echo "  clean            Remove build artifacts"
	@echo ""
	@echo "Shortcuts (override vars on the command line):"
	@echo "  init             -> $(BIN) init --nVoters $(NVOTERS) --public-dir $(PUBLIC_DIR) --secret-dir $(SECRET_DIR)"
	@echo "  keygen           -> $(BIN) keygen --dir $(DIR)"
	@echo "  prove            -> $(BIN) prove --secret-file $(SECRET_FILE) --vote-option $(VOTE_OPTION) --public-dir $(PUBLIC_DIR) --proof-out-dir $(PROOF_OUT_DIR)"
	@echo "  verify           -> $(BIN) verify --proof-file $(PROOF_FILE) --public-dir $(PUBLIC_DIR)"
	@echo ""
	@echo "Debug build: make build DEBUG=1    (adds -tags=debug)"
	@echo "Cross-compile: make build GOOS=linux GOARCH=amd64"

# ==== Build & housekeeping ====
$(OUTDIR):
	@mkdir -p $(OUTDIR)

build: $(OUTDIR)
	@echo ">> building $(BIN) (tags: $(TAGS))"
	GOFLAGS="$(GOFLAGS)" go build $(BUILDFLAGS) -o $(OUTDIR)/$(BIN) $(MAIN)

rebuild: clean build

install:
	@echo ">> installing $(BIN) (tags: $(TAGS))"
	GOFLAGS="$(GOFLAGS)" go install $(BUILDFLAGS) $(MAIN)

run:
	@echo ">> go run $(MAIN) $(ARGS)"
	GOFLAGS="$(GOFLAGS)" go run $(BUILDFLAGS) $(MAIN) $(ARGS)

tidy:
	go mod tidy

clean:
	@echo ">> cleaning"
	rm -rf $(OUTDIR)

# ==== Command shortcuts ====

init: build
	@$(OUTDIR)/$(BIN) init --nVoters $(NVOTERS) --public-dir $(PUBLIC_DIR) --secret-dir $(SECRET_DIR)

keygen: build
	@$(OUTDIR)/$(BIN) keygen --dir $(DIR)

prove: build
	@$(OUTDIR)/$(BIN) prove --secret-file $(SECRET_FILE) --vote-option $(VOTE_OPTION) --public-dir $(PUBLIC_DIR) --proof-out-dir $(PROOF_OUT_DIR)

verify: build
	@$(OUTDIR)/$(BIN) verify --proof-file $(PROOF_FILE) --public-dir $(PUBLIC_DIR)
