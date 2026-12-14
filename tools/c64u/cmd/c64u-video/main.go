// c64u-video shows the C64 Ultimate's video stream in a window.
//
// It is started by "c64u streams listen video" and by the TUI, which have
// already worked out the device and the local address; see package videoexec
// for why the window is a program of its own.
//
// Usage:
//
//	c64u-video --url http://DEVICE:PORT --ip LOCAL_IP [--verbose] [--no-color]
//
// The device password, if any, comes in C64U_PASSWORD.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/api"
	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/output"
	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/video"
	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/videoexec"
)

func main() {
	url := flag.String("url", "", "the device's REST API, http://host:port")
	ip := flag.String("ip", "", "local IP address to receive the stream on")
	verbose := flag.Bool("verbose", false, "log every request")
	noColor := flag.Bool("no-color", false, "plain error messages")
	flag.Parse()

	formatter := output.NewFormatter(false)
	formatter.SetNoColor(*noColor)
	if *url == "" || *ip == "" || flag.NArg() > 0 {
		formatter.Error("Video stream error", []string{
			"c64u-video is started by \"c64u streams listen video\"",
		}) // exits
	}

	client := api.NewClient("", 0, *verbose)
	client.BaseURL = *url
	client.Password = os.Getenv(videoexec.PasswordEnv)

	if err := video.Listen(
		*ip,
		func(ip string) error {
			resp, err := client.StreamsStart("video", ip)
			if err != nil {
				return err
			}
			if resp.HasErrors() {
				return fmt.Errorf("%s", resp.Errors[0])
			}
			return nil
		},
		func() error {
			client.StreamsStop("video") //nolint:errcheck
			return nil
		},
		windowClient(client),
	); err != nil {
		formatter.Error("Video stream error", []string{err.Error()})
	}
}

// windowClient is a copy of c that gives up after two seconds, so the video
// window reports an unreachable device instead of freezing its input for the
// general 30 second timeout.
func windowClient(c *api.Client) *api.Client {
	w := *c
	w.HTTPClient = &http.Client{Timeout: 2 * time.Second}
	return &w
}
