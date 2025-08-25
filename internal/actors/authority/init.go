package authority

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"zksnark-vote/internal/model"
	"zksnark-vote/internal/util"

	"github.com/consensys/gnark-crypto/accumulator/merkletree"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark-crypto/hash"
)

func Init(nVoters int, publicDir string, secretDir string) error {
	if nVoters <= 0 {
		return errors.New("voters must be > 0")
	}

	// Remove old proposal data
	if err := os.RemoveAll(publicDir); err != nil {
		fmt.Println("Error removing public dir:", err)
		return err
	}
	if err := os.RemoveAll(secretDir); err != nil {
		fmt.Println("Error removing secret dir:", err)
		return err
	}

	util.EnsureDir(publicDir)
	util.EnsureDir(secretDir)

	// Generate secret keys and build the merkle tree
	hFunc := hash.NewHash(hash.MIMC_BN254.String())
	merkleTree := merkletree.New(hFunc)
	f, err := os.Create(filepath.Join(publicDir, "merkle_tree.bin"))
	if err != nil {
		fmt.Println("Error creating merkle tree file:", err)
		return err
	}
	defer f.Close()
	for i := 0; i < nVoters; i++ {
		// Generate a new secret element for the voter
		secretElement, err := util.RandElement()
		if err != nil {
			fmt.Println("Error generating secret element:", err)
			return err
		}
		voterSecret := util.ElemToHex(secretElement)
		err = util.WriteJSON(filepath.Join(secretDir, fmt.Sprintf("voter_%d.json", i)), model.VoterSecret{
			VoterIndex: uint64(i),
			Secret:     voterSecret,
		})
		if err != nil {
			fmt.Println("Error writing voter secret to file:", err)
			return err
		}

		// Add the voter secret to the merkle tree
		hFunc.Reset()
		secretBytes := secretElement.Bytes()
		hFunc.Write(secretBytes[:])
		leaf := hFunc.Sum(nil)
		merkleTree.Push(leaf)
		f.Write(leaf)
	}

	// Prepare the file to store the merkle tree leaves (including voter public keys)
	var root fr.Element
	root.SetBytes(merkleTree.Root())
	proposalID, err := util.RandElement()
	if err != nil {
		fmt.Println("Error generating proposal ID:", err)
		return err
	}
	proposalInfo := model.ProposalInfo{
		MerkleRoot: util.ElemToHex(root),
		ProposalID: util.ElemToHex(proposalID),
		NumVoters:  nVoters,
	}
	err = util.WriteJSON(filepath.Join(publicDir, "proposal.json"), proposalInfo)
	if err != nil {
		fmt.Println("Error writing proposal info to file:", err)
		return err
	}

	return nil
}
