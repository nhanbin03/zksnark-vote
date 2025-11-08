# zkSNARK Vote

zkSNARK Vote is a minimal end-to-end demonstration of a private voting flow implemented with [gnark](https://github.com/ConsenSys/gnark). It models two actors:

- **Authority** – prepares a proposal, provisions voter secrets, and verifies submitted proofs.
- **Voter** – derives proving/verification keys for the voting circuit and submits a zero-knowledge proof attesting to a vote.

The demo targets the BN254 curve and showcases a MiMC-based Merkle tree membership proof combined with a nullifier that prevents double voting while keeping the vote choice hidden.

> ⚠️ **Not production ready.** The project uses `unsafekzg` to generate an in-memory trusted setup and stores keys/secrets on disk in plain JSON. It is intended purely for experimentation.

## Project layout

```
cmd/            CLI entrypoint exposing authority and voter commands
internal/
  actors/
    authority/  Authority actions (`init`, `verify`)
    voter/      Voter actions (`keygen`, `prove`)
  circuit/      gnark circuit describing the voting constraints
  model/        Shared data structures exchanged between actors
  util/         Helpers for JSON, randomness, and serialization
```

## Prerequisites

- Go 1.21 or newer (the module is developed against Go 1.25 toolchains)
- A POSIX shell environment (macOS, Linux, WSL)

All Go dependencies are managed with modules; `go mod download` will fetch them automatically the first time you build or run the project.

## Installation

Clone the repository and build the CLI binary:

```bash
git clone https://github.com/your-org/zksnark-vote.git
cd zksnark-vote
make build
```

The compiled binary is written to `bin/zksnark-vote`. You can also run commands
through `go run ./cmd` or use `make install` to place the binary in your
`GOPATH/bin`.

## Getting started

The CLI is located in `cmd/`. You can run the commands directly with `go run ./cmd <command> [flags]`.

### 1. Initialize a proposal (authority)

Generate voter secrets, the proposal description, and persist a Merkle tree with all voter commitments:

```bash
go run ./cmd init \
  --nVoters 8 \
  --public-dir data/public \
  --secret-dir data/secret
```

This writes:

- `data/public/proposal.json` – Merkle root, proposal ID, and voter count
- `data/public/merkle_tree.bin` – serialized leaves used to rebuild proofs
- `data/secret/voter_<i>.json` – secret material for each voter

### 2. Generate proving and verifying keys (voter)

Compile the circuit, create a proving/verifying key pair, and store them next to the proposal:

```bash
go run ./cmd keygen --dir data/public
```

Outputs include `pk.bin`, `vk.bin`, and the serialized circuit (`circuit.cs`). Because the demo relies on `unsafekzg`, the setup is deterministic and should not be used outside of testing.

### 3. Create a vote proof (voter)

Produce a zkSNARK proof for a specific vote (0 = No, 1 = Yes) using the voter's secret file:

```bash
go run ./cmd prove \
  --secret-file data/secret/voter_0.json \
  --vote-option 1 \
  --public-dir data/public \
  --proof-out-dir data/proof
```

The command rebuilds the Merkle proof for the voter, computes a nullifier (`hash(secret, proposalID)`), and writes a `proof.json` bundle containing public inputs plus the PLONK proof.

### 4. Verify the proof (authority)

Check a submitted vote, enforce nullifier uniqueness, and update a running tally:

```bash
go run ./cmd verify \
  --proof-file data/proof/proof.json \
  --public-dir data/public
```

On success the authority records the nullifier in `nullifiers.json` to block double voting and aggregates counts in `results.json`.

## Development tips

- `go fmt ./...` keeps code formatted consistently.
- `go build ./...` ensures the project compiles after changes.
- The circuit lives in `internal/circuit/voting.go`; modifying constraints will require re-running `keygen` to regenerate keys.

## License

This project is released under the [MIT License](LICENSE).
