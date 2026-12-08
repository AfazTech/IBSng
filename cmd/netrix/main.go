package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/AfazTech/IBSng/internal/httpserver"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, out, errOut io.Writer) int {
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
		listen := fs.String("listen", "127.0.0.1:8080", "local numeric loopback IP and port")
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
		addr, err := httpserver.ParseListen(*listen)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		log := slog.New(slog.NewJSONHandler(errOut, nil)).With("category", "app", "module", "http")
		var lc net.ListenConfig
		ln, err := lc.Listen(ctx, "tcp", addr.String())
		if err != nil {
			log.Error("cannot bind HTTP listener", "event", "http.bind_failed")
			return 1
		}
		defer ln.Close()
		if err := httpserver.Serve(ctx, ln, log); err != nil {
			log.Error("HTTP server stopped with error", "event", "http.failed")
			return 1
		}
		return 0
	default:
		fmt.Fprint(errOut, usage)
		return 2
	}
}
