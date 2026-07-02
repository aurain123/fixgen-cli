package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/aurain123/fixgen-cli/internal/fetch"
	"github.com/aurain123/fixgen-cli/internal/gen"
	"github.com/aurain123/fixgen-cli/internal/schema"
)

type options struct {
	source string
	count  int
	seed   int64
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	data, err := load(context.Background(), opts.source)
	if err != nil {
		return err
	}
	sch, err := schema.Parse(data)
	if err != nil {
		return err
	}
	records, err := gen.Generate(sch, opts.count, opts.seed)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	for _, rec := range records {
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return nil
}

func parseArgs(args []string) (options, error) {
	if len(args) == 0 {
		return options{}, errors.New("usage: fixgen <schema.json|url> [--count N] [--seed N]")
	}
	opts := options{source: args[0]}
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	fs.IntVar(&opts.count, "count", 10, "number of records to emit")
	fs.Int64Var(&opts.seed, "seed", 1, "deterministic seed")
	if err := fs.Parse(args[1:]); err != nil {
		return options{}, err
	}
	if opts.count < 0 {
		return options{}, errors.New("count must be non-negative")
	}
	return opts, nil
}

func load(ctx context.Context, source string) ([]byte, error) {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return fetch.Schema(ctx, source)
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("read schema: %w", err)
	}
	return data, nil
}
