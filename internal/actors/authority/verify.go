package authority

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"zksnark-vote/internal/circuit"
	"zksnark-vote/internal/model"
	"zksnark-vote/internal/util"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/plonk"
	plonk_bn254 "github.com/consensys/gnark/backend/plonk/bn254"
	"github.com/consensys/gnark/frontend"
)

func Verify(proofPath string, publicDir string) error {
	// Load proof file
	var voteFile model.VoteFile
	{
		f, err := os.Open(proofPath)
		if err != nil {
			fmt.Println("Error opening proof file:", err)
			return err
		}
		defer f.Close()
		if err := util.ReadJSON(proofPath, &voteFile); err != nil {
			fmt.Println("Error reading proof file:", err)
			return err
		}
	}

	// Load proof from vote file
	raw, err := hex.DecodeString(voteFile.Proof)
	if err != nil {
		return err
	}
	var proof plonk_bn254.Proof
	if _, err := proof.ReadFrom(bytes.NewReader(raw)); err != nil {
		return err
	}

	// Load verifying key
	var vk plonk_bn254.VerifyingKey
	{
		f, err := os.Open(filepath.Join(publicDir, "vk.bin"))
		if err != nil {
			fmt.Println("Error opening verifying key file:", err)
			return err
		}
		defer f.Close()
		if _, err := vk.ReadFrom(f); err != nil {
			fmt.Println("Error reading verifying key file:", err)
			return err
		}
	}

	// Convert inputs
	merkleRootElem, err := util.HexToElem(voteFile.Public.MerkleRoot)
	if err != nil {
		fmt.Println("Error decoding Merkle root hex:", err)
		return err
	}
	proposalIDElem, err := util.HexToElem(voteFile.Public.ProposalID)
	if err != nil {
		fmt.Println("Error decoding proposal ID hex:", err)
		return err
	}
	nullifierElem, err := util.HexToElem(voteFile.Public.Nullifier)
	if err != nil {
		fmt.Println("Error decoding nullifier hex:", err)
		return err
	}

	// Create the circuit assignment
	assignment := circuit.VotingCircuit{
		MerkleRoot: merkleRootElem,
		ProposalID: proposalIDElem,
		Vote:       voteFile.Public.Vote,
		Nullifier:  nullifierElem,
	}

	// Create the public witness
	pubWit, err := frontend.NewWitness(&assignment, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		fmt.Println("Error creating public witness:", err)
		return err
	}

	// Verify the proof
	if err := plonk.Verify(&proof, &vk, pubWit); err != nil {
		fmt.Println("Error verifying proof:", err)
		return err
	}

	// Nullifier replay protection
	nullifiersPath := filepath.Join(publicDir, "nullifiers.json")
	seen := map[string]bool{}
	if _, err := os.Stat(nullifiersPath); err == nil { // Make sure the file exists
		if err := util.ReadJSON(nullifiersPath, &seen); err != nil {
			fmt.Println("Error reading nullifiers file:", err)
			return err
		}
	}
	if seen[voteFile.Public.Nullifier] {
		return fmt.Errorf("double vote detected: nullifier %s already used", voteFile.Public.Nullifier)
	}
	seen[voteFile.Public.Nullifier] = true

	// Save nullifiers
	if err := util.WriteJSON(nullifiersPath, seen); err != nil {
		fmt.Println("Error writing nullifiers file:", err)
		return err
	}

	// Update vote result
	voteResultsPath := filepath.Join(publicDir, "results.json")
	results := map[string]int{}
	if _, err := os.Stat(voteResultsPath); err == nil { // Make sure the file exists
		if err := util.ReadJSON(voteResultsPath, &results); err != nil {
			fmt.Println("Error reading vote results file:", err)
			return err
		}
	}
	if voteFile.Public.Vote == 0 {
		results["no"]++
	} else {
		results["yes"]++
	}
	if err := util.WriteJSON(voteResultsPath, results); err != nil {
		fmt.Println("Error writing vote results file:", err)
		return err
	}

	fmt.Printf("✅ Vote verified")

	return nil
}
