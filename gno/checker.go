package gno

import (
	"context"
	"errors"
	"fmt"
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
	gasFeeDenoms       map[string]struct{}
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
		gasFeeDenoms:       make(map[string]struct{}),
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
	var pollErr error

	status, statusDuration, statusErr := c.client.status(ctx)
	if statusErr != nil {
		c.BaseChecker.RecordRequest("status", statusDuration, statusErr)
		pollErr = errors.Join(pollErr, statusErr)
	} else {
		c.ChainId = status.Result.NodeInfo.Network
		c.NodeVersion = status.Result.NodeInfo.Version
		c.Gno.ChainId = c.ChainId
		c.Gno.NodeVersion = c.NodeVersion
		c.BaseChecker.ChainId = c.ChainId
		c.BaseChecker.NodeVersion = c.NodeVersion
		c.BaseChecker.RecordRequest("status", statusDuration, nil)

		discovered := ""
		if c.AutoDiscoverValidator {
			discovered = status.Result.ValidatorInfo.Address
		}
		c.validatorAddresses = MergeValidatorAddresses(c.ValidatorAddresses, discovered)
		c.ensureWindows()

		latestHeight, _ := strconv.ParseInt(status.Result.SyncInfo.LatestBlockHeight, 10, 64)
		latestTime, _ := time.Parse(time.RFC3339Nano, status.Result.SyncInfo.LatestBlockTime)
		c.recordLatestBlock(latestHeight, latestTime)
		if status.Result.SyncInfo.CatchingUp {
			base.CatchingUp.WithLabelValues(c.LabelValues()...).Set(1)
		} else {
			base.CatchingUp.WithLabelValues(c.LabelValues()...).Set(0)
		}
	}

	if netInfo, err := c.client.NetInfo(ctx); err == nil {
		if peers, parseErr := strconv.ParseFloat(netInfo.Result.NPeers, 64); parseErr == nil {
			base.PeerCount.WithLabelValues(c.LabelValues()...).Set(peers)
		}
	} else {
		pollErr = errors.Join(pollErr, err)
	}

	block, blockErr := c.client.Block(ctx)
	if blockErr != nil {
		return errors.Join(pollErr, blockErr)
	}
	header := block.Result.Block.Header
	blockHeight, _ := strconv.ParseInt(header.Height, 10, 64)
	blockTime, _ := time.Parse(time.RFC3339Nano, header.Time)
	numTxs, _ := strconv.ParseFloat(header.NumTxs, 64)
	totalTxs, _ := strconv.ParseFloat(header.TotalTxs, 64)
	if blockHeight > 0 {
		c.recordLatestBlock(blockHeight, blockTime)
	}
	base.BlockTxs.WithLabelValues(c.LabelValues()...).Set(numTxs)
	base.TotalTxs.WithLabelValues(c.LabelValues()...).Set(totalTxs)

	c.recordGasFees(SummarizeGasFees(block.Result.Block.Data.Txs))

	validators, validatorsErr := c.client.ValidatorsAtHeight(ctx, blockHeight)
	if validatorsErr == nil {
		if err := ensureResponseHeight("validators", validators.Result.BlockHeight, blockHeight); err == nil {
			c.recordValidators(validators)
		} else {
			validatorsErr = err
			pollErr = errors.Join(pollErr, err)
		}
	} else {
		pollErr = errors.Join(pollErr, validatorsErr)
	}

	commit, commitErr := c.client.CommitAtHeight(ctx, blockHeight)
	if commitErr == nil {
		if err := ensureResponseHeight("commit", commit.Result.SignedHeader.Header.Height, blockHeight); err != nil {
			commitErr = err
			pollErr = errors.Join(pollErr, err)
		}
	} else {
		pollErr = errors.Join(pollErr, commitErr)
	}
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

	return pollErr
}

func ensureResponseHeight(endpointType string, got string, want int64) error {
	if want <= 0 {
		return nil
	}
	gotHeight, err := strconv.ParseInt(got, 10, 64)
	if err != nil {
		return fmt.Errorf("%s returned invalid height %q: %w", endpointType, got, err)
	}
	if gotHeight != want {
		return fmt.Errorf("%s returned height %d, want %d", endpointType, gotHeight, want)
	}
	return nil
}

func (c *Checker) recordLatestBlock(height int64, blockTime time.Time) {
	base.LatestBlockHeight.WithLabelValues(c.LabelValues()...).Set(float64(height))
	if !blockTime.IsZero() {
		base.LatestBlockTimestamp.WithLabelValues(c.LabelValues()...).Set(float64(blockTime.Unix()))
		base.BlockDelaySeconds.WithLabelValues(c.LabelValues()...).Set(time.Since(blockTime).Seconds())
	}
}

func (c *Checker) recordGasFees(fees map[string]int64) {
	for denom := range c.gasFeeDenoms {
		if _, ok := fees[denom]; !ok {
			base.GasFeeAmount.WithLabelValues(c.LabelValues(denom)...).Set(0)
		}
	}
	for denom, amount := range fees {
		base.GasFeeAmount.WithLabelValues(c.LabelValues(denom)...).Set(float64(amount))
		c.gasFeeDenoms[denom] = struct{}{}
	}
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

	for _, addr := range c.validatorAddresses {
		status := ClassifySigningStatus(addr, proposer, set, precommits)
		blockTime := time.Now()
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
