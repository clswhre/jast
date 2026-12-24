package main

import (
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/briandowns/spinner"
	"go.yaml.in/yaml/v3"
)

const (
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorReset  = "\033[0m"
)

type Config struct {
	Packages     []string `yaml:"packages"`
	WallpaperURL string   `yaml:"wallpaper_url"`
}

//go:embed logo.txt
var logo string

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

func main() {
	fmt.Println(logo)
	fmt.Println(" # Just Another Setup Tool # ")

	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		printErr(fmt.Sprintf("Could not read %s", configPath), err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		printErr(fmt.Sprintf("Parsing error %s", configPath), err)
	}

	logFile, err := os.Create("jast.log")
	if err != nil {
		printErr("Can't create jast.log", err)
	}
	defer logFile.Close()

	if len(cfg.Packages) > 0 {
		cmd := exec.Command("sudo", "-v")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			printErr("Can't get sudo privileges", err)
		}
	}

	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Start()

	if len(cfg.Packages) > 0 {
		s.Suffix = " apt update ..."
		update := exec.Command("sudo", "apt-get", "update")
		update.Stdout = logFile
		update.Stderr = logFile
		if err := update.Run(); err != nil {
			s.Stop()
			printErr("Err apt-get update", err)
		}
	}

	for _, pkg := range cfg.Packages {
		s.Suffix = fmt.Sprintf(" Installing %s...", pkg)
		cmd := exec.Command("sudo", "apt-get", "install", "-y", pkg)
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		if err := cmd.Run(); err != nil {
			s.Stop()
			printErr(fmt.Sprintf("Got err while installing %s", pkg), err)
		}
	}

	if cfg.WallpaperURL != "" {
		s.Suffix = " Downloading wallpaper..."
		outPath := filepath.Join(os.TempDir(), filepath.Base(cfg.WallpaperURL))

		resp, err := http.Get(cfg.WallpaperURL)
		if err != nil {
			s.Stop()
			printErr("Can't download wallpaper", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			s.Stop()
			printErr(fmt.Sprintf("Server-side error (%d)", resp.StatusCode), nil)
		}

		out, err := os.Create(outPath)
		if err != nil {
			s.Stop()
			printErr("Can't save wallpaper", err)
		}
		defer out.Close()

		if _, err := io.Copy(out, resp.Body); err != nil {
			s.Stop()
			printErr("Error while writing wallpaper", err)
		}

		s.Suffix = " Installing wallpaper..."
		cmd := exec.Command("xfconf-query", "-c", "xfce4-desktop",
			"-p", "/backdrop/screen0/monitor0/workspace0/last-image",
			"-s", outPath)
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		_ = cmd.Run()
	}

	s.Stop()
	printOK("All installed! Happy haxing; l0g :: jast.log")
}
