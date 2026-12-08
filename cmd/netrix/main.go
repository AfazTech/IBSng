package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/AfazTech/IBSng/internal/background"
	"github.com/AfazTech/IBSng/internal/config"
	"github.com/AfazTech/IBSng/internal/httpserver"
	"github.com/AfazTech/IBSng/internal/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, out, errOut io.Writer) (exitCode int) {
	const usage = "Usage: netrix <version|serve|help>\n"
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return 0
	}
	switch args[0] {
	case "help", "-h", "--help":
		if len(args) != 1 {
			fmt.Fprintln(errOut, "unexpected arguments")
			return 2
		}
		fmt.Fprint(out, usage)
		return 0
	case "version", "--version":
		if len(args) != 1 {
			fmt.Fprintln(errOut, "unexpected arguments")
			return 2
		}
		fmt.Fprintf(out, "Netrix development (%s %s/%s)\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return 0
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		fs.SetOutput(errOut)
		listen := fs.String("listen", "", "override local numeric loopback IP and port")
		configPath := fs.String("config", "", "path to JSON configuration")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() != 0 {
			fmt.Fprintln(errOut, "unexpected arguments")
			return 2
		}
		cfg, err := config.Load(*configPath)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "listen" {
				cfg.Listen = *listen
			}
		})
		addr, err := httpserver.ParseListen(cfg.Listen)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		logs, err := logging.OpenConfigured(cfg.Logging, errOut)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		defer func() {
			closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := logs.CloseContext(closeCtx); err != nil {
				fmt.Fprintln(errOut, "cannot close log streams")
				if exitCode == 0 {
					exitCode = 1
				}
			}
		}()
		log := logs.App.With("module", "http")
		var lc net.ListenConfig
		ln, err := lc.Listen(ctx, "tcp", addr.String())
		if err != nil {
			log.Error("cannot bind HTTP listener", "event", "http.bind_failed")
			return 1
		}
		defer ln.Close()
		jobsLog, _ := logs.Logger(logging.Jobs)
		jobs, err := background.Start(ctx, cfg.Workers, jobsLog)
		if err != nil {
			log.Error("background startup failed", "event", "jobs.start_failed")
			return 1
		}
		serveErr := httpserver.ServeWithBackground(ctx, ln, log, logs.Access, logs.Dropped, jobs)
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := errors.Join(serveErr, jobs.Stop(stop)); err != nil {
			log.Error("HTTP server stopped with error", "event", "http.failed")
			return 1
		}
		return 0
	default:
		fmt.Fprint(errOut, usage)
		return 2
	}
}
