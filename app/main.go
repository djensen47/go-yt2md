package main

import (
	"fmt"
	"os"

	lib "github.com/djensen47/go-yt2md"
	"github.com/joho/godotenv"
	cli "github.com/urfave/cli/v2"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file")
	}

	app := &cli.App{
		Name:  "yt2md",
		Usage: "Convert YouTube videos to markdown with frontmatter",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "api-key",
				Aliases:  []string{"k"},
				Usage:    "YouTube API key",
				Required: true,
				EnvVars:  []string{"YOUTUBE_API_KEY"},
			},
			&cli.StringFlag{
				Name:     "gemini-key",
				Aliases:  []string{"g"},
				Usage:    "Gemini API key",
				Required: true,
				EnvVars:  []string{"GEMINI_API_KEY"},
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
			fmt.Println("YouTube API key:", c.String("api-key"))
			fmt.Println("Gemini API key:", c.String("gemini-key"))
			// Create YT2MD instance
			converter := lib.New().
				SetYouTubeAPIKey(c.String("api-key")).
				SetGeminiAPIKey(c.String("gemini-key")).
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
