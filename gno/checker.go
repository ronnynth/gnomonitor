package gno

import (
	"context"
	"strconv"
	"time"

	"gnomonitor/base"
	"gnomonitor/conf"

	"github.com/golang/glog"
)

type Checker struct {
	*conf.Gno
	base.BaseChecker

	ChainName    string
	HostName     string
	ChainId      string
	NodeVersion  string
	ProtocolName string

	ctx                context.Context
	client             *RPCClient
	validatorAddresses []string
	windows            map[string]*SigningWindow
	lastHeight         int64
}

func NewChecker(ctx context.Context, cfg *conf.Gno) *Checker {
	cfg.ApplyDefaults()
	checker := &Checker{
		ctx:                ctx,
		Gno:                cfg,
		ChainName:          cfg.ChainName,
		HostName:           cfg.HostName,
		ChainId:            cfg.ChainId,
		NodeVersion:        cfg.NodeVersion,
		ProtocolName:       cfg.ProtocolName,
		validatorAddresses: MergeValidatorAddresses(cfg.ValidatorAddresses, ""),
		windows:            make(map[string]*SigningWindow),
		BaseChecker: base.BaseChecker{
			ChainName:    cfg.ChainName,
			HostName:     cfg.HostName,
			ChainId:      cfg.ChainId,
			NodeVersion:  cfg.NodeVersion,
			ProtocolName: cfg.ProtocolName,
		},
	}
	checker.client = NewRPCClient(cfg.HttpURL, &checker.BaseChecker)
	checker.ensureWindows()
	return checker
}

func (c *Checker) Start() {
	ticker := base.CheckSecondToTicker(c.CheckSecond, conf.DefaultCheckSecond)
	defer ticker.Stop()

	if err := c.PollOnce(c.ctx); err != nil {
		glog.Errorf("[gno] initial poll failed for %s: %v", c.HostName, err)
	}

	for base.WaitForContextOrTicker(c.ctx, ticker) {
		if err := c.PollOnce(c.ctx); err != nil {
			glog.Errorf("[gno] poll failed for %s: %v", c.HostName, err)
		}
	}
}

func (c *Checker) PollOnce(ctx context.Context) error {
	status, err := c.client.Status(ctx)
	if err != nil {
		return err
	}

	c.ChainId = status.Result.NodeInfo.Network
	c.NodeVersion = status.Result.NodeInfo.Version
	c.Gno.ChainId = c.ChainId
	c.Gno.NodeVersion = c.NodeVersion
	c.BaseChecker.ChainId = c.ChainId
	c.BaseChecker.NodeVersion = c.NodeVersion

	discovered := ""
	if c.AutoDiscoverValidator {
		discovered = status.Result.ValidatorInfo.Address
	}
	c.validatorAddresses = MergeValidatorAddresses(c.ValidatorAddresses, discovered)
	c.ensureWindows()

	latestHeight, _ := strconv.ParseInt(status.Result.SyncInfo.LatestBlockHeight, 10, 64)
	latestTime, _ := time.Parse(time.RFC3339Nano, status.Result.SyncInfo.LatestBlockTime)
	base.LatestBlockHeight.WithLabelValues(c.LabelValues()...).Set(float64(latestHeight))
	if !latestTime.IsZero() {
		base.LatestBlockTimestamp.WithLabelValues(c.LabelValues()...).Set(float64(latestTime.Unix()))
		base.BlockDelaySeconds.WithLabelValues(c.LabelValues()...).Set(time.Since(latestTime).Seconds())
	}
	if status.Result.SyncInfo.CatchingUp {
		base.CatchingUp.WithLabelValues(c.LabelValues()...).Set(1)
	} else {
		base.CatchingUp.WithLabelValues(c.LabelValues()...).Set(0)
	}

	if netInfo, err := c.client.NetInfo(ctx); err == nil {
		if peers, parseErr := strconv.ParseFloat(netInfo.Result.NPeers, 64); parseErr == nil {
			base.PeerCount.WithLabelValues(c.LabelValues()...).Set(peers)
		}
	}

	validators, validatorsErr := c.client.Validators(ctx)
	if validatorsErr == nil {
		c.recordValidators(validators)
	}

	block, blockErr := c.client.Block(ctx)
	if blockErr != nil {
		return blockErr
	}
	header := block.Result.Block.Header
	blockHeight, _ := strconv.ParseInt(header.Height, 10, 64)
	numTxs, _ := strconv.ParseFloat(header.NumTxs, 64)
	totalTxs, _ := strconv.ParseFloat(header.TotalTxs, 64)
	base.BlockTxs.WithLabelValues(c.LabelValues()...).Set(numTxs)
	base.TotalTxs.WithLabelValues(c.LabelValues()...).Set(totalTxs)

	for denom, amount := range SummarizeGasFees(block.Result.Block.Data.Txs) {
		base.GasFeeAmount.WithLabelValues(c.LabelValues(denom)...).Set(float64(amount))
	}

	commit, commitErr := c.client.Commit(ctx)
	if validatorsErr == nil && commitErr == nil && blockHeight > 0 && blockHeight != c.lastHeight {
		c.recordSigning(blockHeight, header.ProposerAddress, validators, commit)
		c.lastHeight = blockHeight
	}

	if numTxs > 0 {
		if results, err := c.client.BlockResults(ctx, blockHeight); err == nil {
			summary := SummarizeBlockResults(results)
			base.GasWanted.WithLabelValues(c.LabelValues()...).Set(float64(summary.GasWanted))
			base.GasUsed.WithLabelValues(c.LabelValues()...).Set(float64(summary.GasUsed))
			base.BlockResultsAvailable.WithLabelValues(c.LabelValues()...).Set(1)
		} else {
			base.BlockResultsAvailable.WithLabelValues(c.LabelValues()...).Set(0)
		}
	} else {
		base.BlockResultsAvailable.WithLabelValues(c.LabelValues()...).Set(1)
		base.GasWanted.WithLabelValues(c.LabelValues()...).Set(0)
		base.GasUsed.WithLabelValues(c.LabelValues()...).Set(0)
	}

	return nil
}

func (c *Checker) recordValidators(validators *ValidatorsResponse) {
	totalPower := float64(0)
	set := ValidatorSetMap(validators.Result.Validators)
	for _, validator := range validators.Result.Validators {
		if power, err := strconv.ParseFloat(validator.VotingPower, 64); err == nil {
			totalPower += power
		}
	}
	base.ValidatorCount.WithLabelValues(c.LabelValues()...).Set(float64(len(validators.Result.Validators)))
	base.TotalVotingPower.WithLabelValues(c.LabelValues()...).Set(totalPower)

	for _, addr := range c.validatorAddresses {
		inSet := float64(0)
		if set[addr] {
			inSet = 1
		}
		base.ValidatorInSet.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(inSet)
	}
}

func (c *Checker) recordSigning(height int64, proposer string, validators *ValidatorsResponse, commit *CommitResponse) {
	set := ValidatorSetMap(validators.Result.Validators)
	precommits := PrecommitMap(commit.Result.SignedHeader.Commit.Precommits)
	blockTime := time.Now()

	for _, addr := range c.validatorAddresses {
		status := ClassifySigningStatus(addr, proposer, set, precommits)
		if ts, ok := precommits[addr]; ok && !ts.IsZero() {
			blockTime = ts
		}

		c.windows[addr].Append(SigningObservation{Height: height, Status: status, Timestamp: blockTime})
		c.exportSigningMetrics(addr)

		if status == StatusSigned || status == StatusProposed {
			base.ValidatorLastSignedTimestamp.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(float64(blockTime.Unix()))
		}
		if status == StatusProposed {
			base.ValidatorLastProposedTimestamp.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(float64(blockTime.Unix()))
		}
	}
}

func (c *Checker) exportSigningMetrics(addr string) {
	window := c.windows[addr]
	counts := window.Counts()
	for _, status := range SigningStatuses {
		base.ValidatorSigningWindowCount.WithLabelValues(c.ValidatorLabelValues(addr, status)...).Set(float64(counts[status]))
	}
	base.ValidatorSigningUptimeRatio.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(window.UptimeRatio())

	slots := window.SlotsNewestFirst()
	for offset, slot := range slots {
		for _, status := range SigningStatuses {
			value := float64(0)
			if slot.Status == status {
				value = 1
			}
			base.ValidatorSigningWindowSlot.WithLabelValues(c.ValidatorLabelValues(addr, strconv.Itoa(offset), status)...).Set(value)
		}
	}
}

func (c *Checker) ensureWindows() {
	for _, addr := range c.validatorAddresses {
		if _, ok := c.windows[addr]; !ok {
			c.windows[addr] = NewSigningWindow(c.SigningWindow)
		}
	}
}

func (c *Checker) GetChainName() string { return c.ChainName }
func (c *Checker) GetHostName() string  { return c.HostName }
func (c *Checker) GetChainId() string   { return c.ChainId }
func (c *Checker) GetNodeVersion() string {
	return c.NodeVersion
}
