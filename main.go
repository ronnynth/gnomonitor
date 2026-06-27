package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "gnomonitor/base"
	"gnomonitor/conf"
	"gnomonitor/sched"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gopkg.in/yaml.v2"
)

var (
	confPath   string
	listenAddr string
	pprofAddr  string
	appConf    = conf.NodeConfig{}
)

func init() {
	flag.StringVar(&confPath, "conf", "./config.yaml", "config file path")
	flag.StringVar(&listenAddr, "listen.addr", ":3002", "HTTP listen address for /metrics and /health")
	flag.StringVar(&pprofAddr, "pprof.addr", "localhost:6062", "pprof listen address; set empty to disable")
	flag.Parse()
}

func loadConf(path string) error {
	yamlFile, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file %s: %w", path, err)
	}
	if err := yaml.Unmarshal(yamlFile, &appConf); err != nil {
		return fmt.Errorf("failed to parse config file %s: %w", path, err)
	}
	appConf.ApplyDefaults()
	if err := validateConfig(&appConf); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	return nil
}

func validateConfig(config *conf.NodeConfig) error {
	if !config.HasTargets() {
		return fmt.Errorf("no gno monitoring targets configured")
	}
	for i, target := range config.Gno {
		if target == nil {
			return fmt.Errorf("gno[%d]: target is nil", i)
		}
		if target.HostName == "" {
			return fmt.Errorf("gno[%d]: hostname is required", i)
		}
		if target.HttpURL == "" {
			return fmt.Errorf("gno[%d]: http_url is required", i)
		}
		if target.ChainName == "" {
			return fmt.Errorf("gno[%d]: chain_name is required", i)
		}
	}
	return nil
}

func setupHTTPServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	return &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
}

func startPprofServer(addr string) {
	if addr == "" {
		return
	}
	pprofServer := &http.Server{
		Addr:         addr,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	go func() {
		if err := pprofServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			glog.Errorf("pprof server error: %v", err)
		}
	}()
}

func gracefulShutdown(ctx context.Context, cancel context.CancelFunc, controller *sched.Controller, server *http.Server) {
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	sig := <-term
	glog.Infof("received signal %v, starting graceful shutdown", sig)

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 30*time.Second)
	defer shutdownCancel()

	controller.Stop()
	cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		glog.Errorf("server shutdown error: %v", err)
	}
}

func main() {
	defer glog.Flush()

	if err := loadConf(confPath); err != nil {
		glog.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	controller := sched.NewController(ctx, &appConf)
	server := setupHTTPServer(listenAddr)
	startPprofServer(pprofAddr)
	go gracefulShutdown(ctx, cancel, controller, server)

	controller.Start()
	glog.Infof("HTTP server listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		glog.Errorf("HTTP server error: %v", err)
	}
}
