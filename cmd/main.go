package main

import (
	"flag"
	"fmt"
	"os"
	"zksnark-vote/internal/actors/authority"
	"zksnark-vote/internal/actors/verifier"
	"zksnark-vote/internal/actors/voter"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: zksnark-vote <command>")
		return
	}

	command := os.Args[1]
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	switch command {
	case "init":
		nVoters := fs.Int("nVoters", 8, "Number of voters")
		publicDir := fs.String("public-dir", "data/public", "Public directory")
		secretDir := fs.String("secret-dir", "data/secret", "Secret directory")
		fs.Parse(os.Args[2:])
		err := authority.Init(*nVoters, *publicDir, *secretDir)
		if err != nil {
			fmt.Println("Error initializing authority:", err)
		}
	case "keygen":
		dir := fs.String("dir", "data/public", "Directory containing proposal.json")
		fs.Parse(os.Args[2:])
		err := voter.KeyGen(*dir)
		if err != nil {
			fmt.Println("Error generating keys:", err)
		}
	case "prove":
		voterSecretPath := fs.String("secret-file", "data/secret/voter.json", "Path to voter secret")
		voteOption := fs.Int("vote-option", 0, "Vote option")
		publicDir := fs.String("public-dir", "data/public", "Public directory")
		proofOutDir := fs.String("proof-out-dir", "data/proof", "Proof output directory")
		fs.Parse(os.Args[2:])
		err := voter.Prove(*voterSecretPath, *voteOption, *publicDir, *proofOutDir)
		if err != nil {
			fmt.Println("Error generating proof:", err)
		}
	case "verify":
		proofPath := fs.String("proof-file", "data/proof/proof.json", "Path to proof file")
		publicDir := fs.String("public-dir", "data/public", "Public directory")
		fs.Parse(os.Args[2:])
		err := verifier.Verify(*proofPath, *publicDir)
		if err != nil {
			fmt.Println("Error verifying proof:", err)
		}
	default:
		fmt.Println("Unknown command:", command)
	}
}
