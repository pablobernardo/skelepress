package main

import (
	"github.com/pablobernardo/skelepress/internal/cli"
	"os"
)

func main() { os.Exit(cli.Run(os.Args[1:], os.Stdout)) }
