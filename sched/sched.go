package sched

import (
	"context"
	"sync"

	"gnomonitor/base"
	"gnomonitor/conf"
	"gnomonitor/gno"

	"github.com/golang/glog"
)

type Controller struct {
	ctx      context.Context
	cancel   context.CancelFunc
	checkers []base.CheckerTrait
	conf     *conf.NodeConfig
	wg       sync.WaitGroup
	stopped  bool
	mu       sync.RWMutex
}

func NewController(parent context.Context, config *conf.NodeConfig) *Controller {
	ctx, cancel := context.WithCancel(parent)
	controller := &Controller{
		ctx:    ctx,
		cancel: cancel,
		conf:   config,
	}

	for i, gnoConf := range config.Gno {
		if gnoConf == nil {
			glog.Errorf("gno config[%d] is nil, skipping", i)
			continue
		}
		gnoConf.ApplyDefaults()
		checker := gno.NewChecker(ctx, gnoConf)
		controller.checkers = append(controller.checkers, checker)
	}

	return controller
}

func (c *Controller) Start() {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		glog.Warning("controller is already stopped")
		return
	}
	c.mu.Unlock()

	for _, checker := range c.checkers {
		if checker == nil {
			continue
		}
		c.wg.Add(1)
		go c.startChecker(checker)
	}
}

func (c *Controller) startChecker(checker base.CheckerTrait) {
	defer c.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf("checker %s (%s) panic recovered: %v", checker.GetHostName(), checker.GetChainName(), r)
		}
	}()
	checker.Start()
}

func (c *Controller) Stop() {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return
	}
	c.stopped = true
	c.mu.Unlock()

	c.cancel()
	c.wg.Wait()
}

func (c *Controller) IsStopped() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.stopped
}

func (c *Controller) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"total_checkers": len(c.checkers),
		"gno_checkers":   len(c.conf.Gno),
		"stopped":        c.IsStopped(),
	}
}
