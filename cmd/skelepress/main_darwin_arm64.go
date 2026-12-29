//go:build !ios

package main

import (
	"os"

	"github.com/pablobernardo/skelepress/internal/cli"
	"github.com/pablobernardo/skelepress/internal/minimalpdf"
)

func main() {
	minimalpdf.RunWorkerIfRequested()
	os.Exit(cli.Run(os.Args[1:], os.Stdout))
}
