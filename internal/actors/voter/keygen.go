package voter

import (
	"fmt"
	"os"
	"path/filepath"
	"zksnark-vote/internal/circuit"
	"zksnark-vote/internal/model"
	"zksnark-vote/internal/util"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/plonk"
	cs "github.com/consensys/gnark/constraint/bn254"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/scs"
	"github.com/consensys/gnark/test/unsafekzg"
)

func KeyGen(dir string) error {
	var proposalInfo model.ProposalInfo
	err := util.ReadJSON(dir+"/proposal.json", &proposalInfo)
	if err != nil {
		fmt.Println("Error reading proposal info from file:", err)
		return err
	}

	// Get the tree height
	height := 0
	for (1 << height) <= proposalInfo.NumVoters {
		height++
	}

	circuit := circuit.VotingCircuit{
		// ProofSet:  make([]frontend.Variable, height),
		ProofPath: make([]frontend.Variable, height),
	}

	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), scs.NewBuilder, &circuit)
	if err != nil {
		fmt.Println("Error compiling circuit:", err)
		return err

	}

	// For demo only, not safe in production
	scs := ccs.(*cs.SparseR1CS)
	srs, srsLagrange, err := unsafekzg.NewSRS(scs)
	if err != nil {
		fmt.Println("Error creating SRS:", err)
		return err
	}

	pk, vk, err := plonk.Setup(ccs, srs, srsLagrange)
	if err != nil {
		fmt.Println("Error setting up PLONK:", err)
		return err
	}

	// Save keys and circuit
	if err := util.EnsureDir(dir); err != nil {
		fmt.Println("Error ensuring directory:", err)
		return err
	}
	{
		f, err := os.Create(filepath.Join(dir, "pk.bin"))
		if err != nil {
			fmt.Println("Error creating public key file:", err)
			return err
		}
		defer f.Close()
		if _, err := pk.WriteTo(f); err != nil {
			fmt.Println("Error writing public key to file:", err)
			return err
		}
	}
	{
		f, err := os.Create(filepath.Join(dir, "vk.bin"))
		if err != nil {
			fmt.Println("Error creating verification key file:", err)
			return err
		}
		defer f.Close()
		if _, err := vk.WriteTo(f); err != nil {
			fmt.Println("Error writing verification key to file:", err)
			return err
		}
	}
	{
		f, err := os.Create(filepath.Join(dir, "circuit.cs"))
		if err != nil {
			fmt.Println("Error creating circuit file:", err)
			return err
		}
		defer f.Close()
		if _, err := ccs.WriteTo(f); err != nil {
			fmt.Println("Error writing circuit to file:", err)
			return err
		}
	}

	return nil
}
