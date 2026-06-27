package gno

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

type StatusResponse struct {
	Result StatusResult `json:"result"`
	Error  *rpcError    `json:"error"`
}

type StatusResult struct {
	NodeInfo      NodeInfo      `json:"node_info"`
	SyncInfo      SyncInfo      `json:"sync_info"`
	ValidatorInfo ValidatorInfo `json:"validator_info"`
	BuildVersion  string        `json:"build_version"`
}

type NodeInfo struct {
	Network string `json:"network"`
	Version string `json:"version"`
	Moniker string `json:"moniker"`
}

type SyncInfo struct {
	LatestBlockHeight string `json:"latest_block_height"`
	LatestBlockTime   string `json:"latest_block_time"`
	CatchingUp        bool   `json:"catching_up"`
}

type ValidatorInfo struct {
	Address     string `json:"address"`
	VotingPower string `json:"voting_power"`
}

type NetInfoResponse struct {
	Result NetInfoResult `json:"result"`
	Error  *rpcError     `json:"error"`
}

type NetInfoResult struct {
	NPeers string `json:"n_peers"`
}

type ValidatorsResponse struct {
	Result ValidatorsResult `json:"result"`
	Error  *rpcError        `json:"error"`
}

type ValidatorsResult struct {
	BlockHeight string      `json:"block_height"`
	Validators  []Validator `json:"validators"`
}

type Validator struct {
	Address     string `json:"address"`
	VotingPower string `json:"voting_power"`
}

type BlockResponse struct {
	Result BlockResult `json:"result"`
	Error  *rpcError   `json:"error"`
}

type BlockResult struct {
	BlockMeta BlockMeta `json:"block_meta"`
	Block     Block     `json:"block"`
}

type BlockMeta struct {
	Header Header `json:"header"`
}

type Block struct {
	Header Header    `json:"header"`
	Data   BlockData `json:"data"`
}

type BlockData struct {
	Txs []string `json:"txs"`
}

type Header struct {
	ChainID         string `json:"chain_id"`
	Height          string `json:"height"`
	Time            string `json:"time"`
	NumTxs          string `json:"num_txs"`
	TotalTxs        string `json:"total_txs"`
	ProposerAddress string `json:"proposer_address"`
}

type CommitResponse struct {
	Result CommitResult `json:"result"`
	Error  *rpcError    `json:"error"`
}

type CommitResult struct {
	SignedHeader SignedHeader `json:"signed_header"`
}

type SignedHeader struct {
	Header Header `json:"header"`
	Commit Commit `json:"commit"`
}

type Commit struct {
	Precommits []Precommit `json:"precommits"`
}

type Precommit struct {
	ValidatorAddress string `json:"validator_address"`
	Timestamp        string `json:"timestamp"`
}

type BlockResultsResponse struct {
	Result BlockResultsResult `json:"result"`
	Error  *rpcError          `json:"error"`
}

type BlockResultsResult struct {
	Height  string           `json:"height"`
	Results DeliverTxResults `json:"results"`
}

type DeliverTxResults struct {
	DeliverTx []DeliverTx `json:"deliver_tx"`
}

type DeliverTx struct {
	GasWanted string `json:"GasWanted"`
	GasUsed   string `json:"GasUsed"`
}
