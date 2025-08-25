package model

type ProposalInfo struct {
	MerkleRoot string `json:"merkle_root"`
	ProposalID string `json:"proposal_id"`
	NumVoters  int    `json:"num_voters"`
}

type VoterSecret struct {
	VoterIndex uint64 `json:"voter_index"`
	Secret     string `json:"secret"`
}

type VoteFile struct {
	Public VotePublic `json:"public"`
	Proof  string     `json:"proof"`
}

type VotePublic struct {
	MerkleRoot string `json:"merkle_root"`
	ProposalID string `json:"proposal_id"`
	Vote       int    `json:"vote"`
	Nullifier  string `json:"nullifier"`
}
