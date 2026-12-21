//go:build !ios

// Command pdfqual is a temporary, private qualification entry point.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/pablobernardo/skelepress/internal/minimalpdf"
)

func main() {
	minimalpdf.RunWorkerIfRequested()
	flags := flag.NewFlagSet("pdfqual", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	names := []string{"workspace", "archive", "sha256", "pandoc", "xelatex"}
	values := make(map[string]string)
	var duplicate error
	for _, name := range names {
		flags.Func(name, "", func(value string) error {
			if _, seen := values[name]; seen {
				duplicate = fmt.Errorf("duplicate option: -%s", name)
				return duplicate
			}
			values[name] = value
			return nil
		})
	}
	if flags.Parse(os.Args[1:]) != nil || flags.NArg() != 0 || len(values) != len(names) {
		if duplicate != nil {
			fmt.Fprintln(os.Stderr, duplicate)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "usage: pdfqual -workspace DIR -archive FILE -sha256 PIN -pandoc FILE -xelatex FILE (absolute paths)")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	warning, err := minimalpdf.Qualify(ctx, values["workspace"], values["archive"], values["sha256"], values["pandoc"], values["xelatex"])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("published: output/report-recorded.pdf and output/report-recorded.md")
	if warning {
		fmt.Fprintln(os.Stderr, "cleanup warning: preserve the workspace for recovery")
	}
}
