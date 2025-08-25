package circuit

import (
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/std/accumulator/merkle"
	"github.com/consensys/gnark/std/hash/mimc"
)

type VotingCircuit struct {
	// Public fields
	MerkleRoot frontend.Variable `gnark:",public"`
	ProposalID frontend.Variable `gnark:",public"`
	Vote       frontend.Variable `gnark:",public"` // 0 = No, 1 = Yes
	Nullifier  frontend.Variable `gnark:",public"`

	// Private fields
	VoterSecret frontend.Variable
	VoterID     frontend.Variable
	ProofPath   []frontend.Variable
}

func (c *VotingCircuit) Define(api frontend.API) error {
	hFunc, err := mimc.New(api)
	if err != nil {
		return err
	}

	// Vote constraint: vote is 0 or 1
	api.AssertIsLessOrEqual(0, c.Vote)
	api.AssertIsLessOrEqual(c.Vote, 1)

	// Nullifier constraint: nullifier = hash(voter_secret, proposal_id)
	hFunc.Reset()
	hFunc.Write(c.VoterSecret, c.ProposalID)
	api.AssertIsEqual(c.Nullifier, hFunc.Sum())

	// Merkle proof constraint: merkle_root = root of merkle tree containing voter_secret
	merkleProof := merkle.MerkleProof{
		RootHash: c.MerkleRoot,
		Path:     c.ProofPath,
	}
	merkleProof.VerifyProof(api, hFunc, c.VoterID)

	return nil
}
