//go:build !darwin || !arm64 || ios

package main

import (
	"os"

	"github.com/pablobernardo/skelepress/internal/cli"
)

func main() { os.Exit(cli.Run(os.Args[1:], os.Stdout)) }
