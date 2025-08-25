package voter

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"zksnark-vote/internal/circuit"
	"zksnark-vote/internal/model"
	"zksnark-vote/internal/util"

	"github.com/consensys/gnark-crypto/accumulator/merkletree"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark-crypto/hash"
	"github.com/consensys/gnark/backend/plonk"
	plonk_bn254 "github.com/consensys/gnark/backend/plonk/bn254"
	cs_bn254 "github.com/consensys/gnark/constraint/bn254"
	"github.com/consensys/gnark/frontend"
)

func Prove(voterSecretPath string, voteOption int, publicDir string, proofOutDir string) error {
	util.EnsureDir(proofOutDir)

	// Load proposal + secret
	var proposal model.ProposalInfo
	{
		f, err := os.Open(filepath.Join(publicDir, "proposal.json"))
		if err != nil {
			fmt.Println("Error opening proposal file:", err)
			return err
		}
		defer f.Close()
		if err := util.ReadJSON(filepath.Join(publicDir, "proposal.json"), &proposal); err != nil {
			fmt.Println("Error reading proposal file:", err)
			return err
		}
	}
	var voterSecret model.VoterSecret
	{
		f, err := os.Open(voterSecretPath)
		if err != nil {
			fmt.Println("Error opening voter secret file:", err)
			return err
		}
		defer f.Close()
		if err := util.ReadJSON(voterSecretPath, &voterSecret); err != nil {
			fmt.Println("Error reading voter secret file:", err)
			return err
		}
	}

	// Rebuild the tree
	hFunc := hash.NewHash(hash.MIMC_BN254.String())
	treeFile, err := os.Open(filepath.Join(publicDir, "merkle_tree.bin"))
	if err != nil {
		fmt.Println("Error opening merkle tree file:", err)
		return err
	}
	defer treeFile.Close()
	merkleRoot, proofPath, numLeaves, err := merkletree.BuildReaderProof(treeFile, hFunc, 32, voterSecret.VoterIndex)
	if err != nil {
		fmt.Println("Error building merkle proof:", err)
		return err
	}

	// Verify in plain go
	verified := merkletree.VerifyProof(hFunc, merkleRoot, proofPath, voterSecret.VoterIndex, numLeaves)
	if !verified {
		fmt.Println("The merkle proof in plain go should pass")
		return fmt.Errorf("merkle proof verification failed")
	}

	// Load ccs and proving key
	var ccs cs_bn254.SparseR1CS
	var pk plonk_bn254.ProvingKey
	{
		f, err := os.Open(filepath.Join(publicDir, "pk.bin"))
		if err != nil {
			fmt.Println("Error opening proving key file:", err)
			return err
		}
		defer f.Close()
		if _, err := pk.ReadFrom(f); err != nil {
			fmt.Println("Error reading proving key file:", err)
			return err
		}
	}
	{
		f, err := os.Open(filepath.Join(publicDir, "circuit.cs"))
		if err != nil {
			fmt.Println("Error opening circuit file:", err)
			return err
		}
		defer f.Close()
		if _, err := ccs.ReadFrom(f); err != nil {
			fmt.Println("Error reading circuit file:", err)
			return err
		}
	}

	// Convert inputs
	proposalIDElem, err := util.HexToElem(proposal.ProposalID)
	if err != nil {
		fmt.Println("Error decoding proposal ID hex:", err)
		return err
	}
	secretElem, err := util.HexToElem(voterSecret.Secret)
	if err != nil {
		fmt.Println("Error decoding voter secret hex:", err)
		return err
	}
	merkleRootElem, err := util.HexToElem(proposal.MerkleRoot)
	if err != nil {
		fmt.Println("Error decoding Merkle root hex:", err)
		return err
	}

	// Create nullifier (requires fr.Element for hashing)
	hFunc.Reset()
	_, err = hFunc.Write(secretElem.Marshal())
	if err != nil {
		fmt.Println("Error writing voter secret to hash function:", err)
		return err
	}
	_, err = hFunc.Write(proposalIDElem.Marshal())
	if err != nil {
		fmt.Println("Error writing proposal ID to hash function:", err)
		return err
	}
	nullifier := hFunc.Sum(nil)

	// Create circuit assignment
	height := len(proofPath)
	assignment := circuit.VotingCircuit{
		MerkleRoot:  merkleRootElem,
		ProposalID:  proposalIDElem,
		Vote:        voteOption,
		Nullifier:   new(big.Int).SetBytes(nullifier),
		VoterSecret: secretElem,
		VoterID:     voterSecret.VoterIndex,
		ProofPath:   make([]frontend.Variable, height),
	}
	for i := range height {
		var e fr.Element
		e.SetBytes(proofPath[i])
		assignment.ProofPath[i] = e
	}

	// Create the witness
	witness, err := frontend.NewWitness(&assignment, ecc.BN254.ScalarField())
	if err != nil {
		fmt.Println("Error creating witness:", err)
		return err
	}

	// Generate proof
	proof, err := plonk.Prove(&ccs, &pk, witness)
	if err != nil {
		fmt.Println("Error generating proof:", err)
		return err
	}

	// Serialize proof
	var buf bytes.Buffer
	if _, err := proof.WriteTo(&buf); err != nil {
		return err
	}
	proofHex := hex.EncodeToString(buf.Bytes())

	// Write proof to file
	out := model.VoteFile{
		Public: model.VotePublic{
			MerkleRoot: proposal.MerkleRoot,
			ProposalID: proposal.ProposalID,
			Vote:       voteOption,
			Nullifier:  hex.EncodeToString(nullifier),
		},
		Proof: proofHex,
	}
	proofFile := filepath.Join(proofOutDir, "proof.json")
	if err := util.WriteJSON(proofFile, out); err != nil {
		fmt.Println("Error writing proof to file:", err)
		return err
	}

	return nil
}
