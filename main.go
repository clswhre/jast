package main

import (
	_ "embed"
	"fmt"
	"os"
	"time"

	"github.com/briandowns/spinner"
)

//go:embed logo.txt
var logo string

func main() {
	fmt.Println(logo)

	path := "config.yaml"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	cfg, err := loadConfig(path)
	if err != nil {
		printErr("Can't load "+path, err)
	}

	logFile, err := os.Create("jast.log")
	if err != nil {
		printErr("Can't create jast.log", err)
	}
	defer logFile.Close()

	if len(cfg.Packages) > 0 {
		if err := askSudo(); err != nil {
			printErr("Can't get sudo privileges", err)
		}
	}

	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Start()
	fail := func(msg string, err error) {
		s.Stop()
		printErr(msg, err)
	}

	if len(cfg.Packages) > 0 {
		s.Suffix = " apt update ..."
		if err := aptUpdate(logFile); err != nil {
			fail("Err apt-get update", err)
		}
	}
	for _, pkg := range cfg.Packages {
		s.Suffix = fmt.Sprintf(" Installing %s...", pkg)
		if err := aptInstall(pkg, logFile); err != nil {
			fail("Got err while installing "+pkg, err)
		}
	}
	if cfg.WallpaperURL != "" {
		s.Suffix = " Setting wallpaper..."
		if err := setupWallpaper(cfg.WallpaperURL, logFile); err != nil {
			fail("Wallpaper failed", err)
		}
	}

	s.Stop()
	printOK("All installed! Happy haxing; l0g :: jast.log")
}
