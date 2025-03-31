package main

import (
	"fmt"
	"os"

	lib "github.com/djensen47/go-yt2md"
	cli "github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "yt2md",
		Usage: "Convert YouTube videos to markdown with frontmatter",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "api-key",
				Aliases:  []string{"k"},
				Usage:    "YouTube API key",
				Required: true,
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output file path (optional)",
				Value:   "",
			},
		},
		Action: func(c *cli.Context) error {
			// Get the URL from the first argument
			if c.NArg() != 1 {
				return fmt.Errorf("YouTube URL is required")
			}
			url := c.Args().First()

			// Create YT2MD instance
			converter := lib.New().
				SetAPIKey(c.String("api-key")).
				SetURL(url)

			// Set output file if provided
			if output := c.String("output"); output != "" {
				converter.SetOutputFilename(output)
			}

			// Convert the video
			return converter.Convert()
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
