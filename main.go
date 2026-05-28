package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "up":
		if err := runUp(os.Args[2:]); err != nil {
			log.Printf("error: %v", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		log.Printf("unknown command: %s", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func runUp(args []string) error {
	fs := flag.NewFlagSet("up", flag.ExitOnError)
	configPath := fs.String("c", ".kpf.yaml", "path to config file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("kpf starting %d port forward(s)", len(cfg.Forwards))

	s := NewSupervisor(cfg)
	if err := s.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	log.Printf("kpf stopped")
	return nil
}

func printUsage() {
	_, err := fmt.Fprintf(os.Stderr, `kpf - Kubernetes port-forward supervisor
	
	Usage:
	  kpf up [-c .kpf.yaml]
	
	Commands:
	  up      Start and supervise all configured port forwards
	
	Options:
	  -c      Path to YAML config file. Defaults to .kpf.yaml
	
	`)
	if err != nil {
		return
	}
}
