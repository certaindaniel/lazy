package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/urfave/cli"
)

type (
	// Config information.
	Config struct {
		url    string
		mode   string
		output string
	}
)

const defaultOutput = "~/Downloads/mp3"

var config Config

func main() {
	app := cli.NewApp()
	app.Name = "youtube-dl mp3"
	app.Usage = "download the audio of a video link as mp3 with youtube-dl"
	app.UsageText = "go run lazy.go -u [URL]\n   go run lazy.go [URL]"
	app.Action = run
	app.Flags = []cli.Flag{
		cli.StringFlag{
			Name:  "url,u",
			Usage: "url: video link",
		},
		cli.StringFlag{
			Name:  "mode,m",
			Usage: "mode: mp3, others",
		},
		cli.StringFlag{
			Name:  "output,o",
			Value: defaultOutput,
			Usage: "output: folder to save the files in",
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func run(c *cli.Context) error {
	config = Config{
		url:    c.String("url"),
		mode:   c.String("mode"),
		output: c.String("output"),
	}

	// Allow the link to be passed without -u: `go run lazy.go [URL]`.
	if config.url == "" {
		config.url = c.Args().First()
	}
	config.url = strings.TrimSpace(config.url)
	if config.url == "" {
		cli.ShowAppHelp(c)
		return cli.NewExitError("\nerror: missing video link, use -u [URL]", 1)
	}
	if config.output == "" {
		config.output = defaultOutput
	}
	config.output = expandHome(config.output)

	if _, err := exec.LookPath("youtube-dl"); err != nil {
		return cli.NewExitError("error: youtube-dl not found in PATH, install it first (macOS: brew install youtube-dl ffmpeg)", 1)
	}

	switch config.mode {
	case "", "mp3":
		return mp3()
	default:
		fmt.Printf("mode %q is not supported yet, using mp3\n", config.mode)
		return mp3()
	}
}

// mp3Args returns the youtube-dl arguments to download url as mp3 into dir.
func mp3Args(url, dir string) []string {
	template := filepath.Join(dir, "%(playlist)s", "%(title)s.%(ext)s")
	return []string{"-x", "--audio-format", "mp3", "--audio-quality", "0", "-o", template, url}
}

func mp3() error {
	fmt.Println("link:", config.url)
	fmt.Println("mode:", config.mode)
	fmt.Println("output:", config.output)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd := exec.Command("youtube-dl", mp3Args(config.url, config.output)...)

	// Writing through the MultiWriters directly lets cmd.Run wait until all
	// output has been copied, so nothing is cut off at the end.
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	if err := cmd.Run(); err != nil {
		return cli.NewExitError(fmt.Sprintf("youtube-dl failed: %s", err), 1)
	}
	outStr, errStr := stdoutBuf.String(), stderrBuf.String()
	fmt.Printf("\nout:\n%s\nerr:\n%s\n", outStr, errStr)

	return nil
}

// expandHome expands a leading "~" or "~/" to the user home directory.
// Shells only expand an unquoted ~, so the default "~/Downloads/mp3"
// and a quoted -o "~/Music" would otherwise reach youtube-dl literally.
func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, path[2:])
}
