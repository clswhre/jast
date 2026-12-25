package main

import (
	"fmt"
	"os"
)

const (
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorReset  = "\033[0m"
)

func printErr(msg string, err error) {
	fmt.Fprintf(os.Stderr, "\n%s[✖] %s%s\n", colorRed, msg, colorReset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "    %sError:%s %v\n", colorYellow, colorReset, err)
	}
	fmt.Fprintf(os.Stderr, "    Details: jast.log\n\n")
	os.Exit(1)
}

func printOK(msg string) {
	fmt.Printf("%s[✔] %s%s\n", colorGreen, msg, colorReset)
}
