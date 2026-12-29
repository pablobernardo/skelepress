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
	required := []string{"archive", "sha256"}
	tools := []string{"pandoc", "xelatex"}
	names := append(append(required, tools...), "workspace", "config", "publish-dir")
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
	parseErr := flags.Parse(os.Args[1:])
	_, hasConfig := values["config"]
	_, hasDestination := values["publish-dir"]
	workspace, hasWorkspace := values["workspace"]
	_, hasArchive := values["archive"]
	_, hasDigest := values["sha256"]
	missing := hasArchive != hasDigest
	if !hasConfig {
		missing = !hasWorkspace || !hasArchive || !hasDigest
		for _, name := range tools {
			if _, present := values[name]; !present {
				missing = true
			}
		}
	}
	if parseErr != nil || flags.NArg() != 0 || missing || hasConfig != hasDestination {
		if duplicate != nil {
			fmt.Fprintln(os.Stderr, duplicate)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "usage: pdfqual -workspace DIR -archive FILE -sha256 PIN -pandoc FILE -xelatex FILE (absolute paths)")
		if hasConfig || hasDestination {
			fmt.Fprintln(os.Stderr, "project: pdfqual -config FILE [-workspace EMPTY_PRIVATE_DIR] -publish-dir NEW_DIR [-archive FILE -sha256 PIN] [-pandoc FILE] [-xelatex FILE] (embedded config/publication paths may be relative; private publication parent)")
		}
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if hasConfig {
		option := func(name string) *string {
			if value, present := values[name]; present {
				return &value
			}
			return nil
		}
		var pdf, markdown string
		var err error
		if hasArchive {
			pdf, markdown, err = minimalpdf.QualifyProjectWithTools(ctx, values["config"], option("workspace"), values["publish-dir"], values["archive"], values["sha256"], option("pandoc"), option("xelatex"))
		} else {
			pdf, markdown, err = minimalpdf.QualifyProjectWithEmbeddedResources(ctx, values["config"], option("workspace"), values["publish-dir"], option("pandoc"), option("xelatex"))
		}
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("published: %s and %s\n", pdf, markdown)
		return
	}
	warning, err := minimalpdf.Qualify(ctx, workspace, values["archive"], values["sha256"], values["pandoc"], values["xelatex"])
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
