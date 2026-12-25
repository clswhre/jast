package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func setupWallpaper(url string, log io.Writer) error {
	path, err := downloadWallpaper(url)
	if err != nil {
		return err
	}
	return applyWallpaper(path, log)
}

func downloadWallpaper(url string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".local", "share", "jast")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server returned %d", resp.StatusCode)
	}

	path := filepath.Join(dir, filepath.Base(url))
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, resp.Body)
	return path, errors.Join(err, out.Close())
}

func applyWallpaper(path string, log io.Writer) error {
	list, err := exec.Command("xfconf-query", "-c", "xfce4-desktop", "-l").Output()
	if err != nil {
		return err
	}
	found := false
	for _, prop := range strings.Fields(string(list)) {
		if !strings.HasSuffix(prop, "/last-image") {
			continue
		}
		if err := run(log, "xfconf-query", "-c", "xfce4-desktop", "-p", prop, "-s", path); err != nil {
			return err
		}
		found = true
	}
	if !found {
		return errors.New("no wallpaper property found")
	}
	return nil
}
