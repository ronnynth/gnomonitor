package gno

import (
	"context"

	"gnomonitor/base"
	"gnomonitor/conf"
)

type Checker struct {
	*conf.Gno
	base.BaseChecker
	ctx context.Context
}

func NewChecker(ctx context.Context, cfg *conf.Gno) *Checker {
	return &Checker{
		ctx: ctx,
		Gno: cfg,
		BaseChecker: base.BaseChecker{
			ChainName:    cfg.ChainName,
			HostName:     cfg.HostName,
			ChainId:      cfg.ChainId,
			NodeVersion:  cfg.NodeVersion,
			ProtocolName: cfg.ProtocolName,
		},
	}
}

func (c *Checker) Start() {}

func (c *Checker) GetChainName() string { return c.Gno.ChainName }
func (c *Checker) GetHostName() string  { return c.Gno.HostName }
func (c *Checker) GetChainId() string   { return c.Gno.ChainId }
func (c *Checker) GetNodeVersion() string {
	return c.Gno.NodeVersion
}
