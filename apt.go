package main

import (
	"io"
	"os"
	"os/exec"
)

// run запускає команду і пише її вивід у лог
func run(log io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = log, log
	return cmd.Run()
}

func askSudo() error {
	cmd := exec.Command("sudo", "-v")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func aptUpdate(log io.Writer) error {
	return run(log, "sudo", "apt-get", "update")
}

func aptInstall(pkg string, log io.Writer) error {
	return run(log, "sudo", "env", "DEBIAN_FRONTEND=noninteractive",
		"apt-get", "install", "-y", pkg)
}
