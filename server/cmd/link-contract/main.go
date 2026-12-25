package main

import (
	"fmt"
	"os"

	"github.com/xicko/tsynapse/server/internal/linkcontract"
)

func main() {
	if err := write(); err != nil {
		fmt.Fprintln(os.Stderr, "link-contract:", err)
		os.Exit(1)
	}
}

func write() error {
	document, err := linkcontract.Document(os.DirFS("internal/nodelink"), os.DirFS("internal/backuplink"))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(document)
	return err
}
