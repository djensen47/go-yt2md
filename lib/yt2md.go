package yt2md

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/djensen47/go-yt2md/internal"
	"github.com/gosimple/slug"
)

const markdownTemplate = `---
title: {{.Title}}
date: {{.Date}}
date_added: {{.DateAdded}}
video_id: {{.VideoID}}
video_url: {{.VideoURL}}
channel_name: {{.ChannelName}}
channel_url: {{.ChannelURL}}
image: {{.Image}}
summary: {{.Summary}}
slug: {{.Slug}}
---

# {{.Title}}

{{.Description}}

Watch the video on [YouTube]({{.VideoURL}})`

// YT2MD is the main interface for the YouTube to Markdown converter
type YT2MD interface {
	// Convert processes the YouTube URL and generates markdown content
	Convert() error
	// GetVideoData returns the processed video data
	GetVideoData() *VideoData
	// SetAPIKey sets the YouTube API key
	SetAPIKey(key string) YT2MD
	// SetOutputFilename sets the output filename path
	SetOutputFilename(path string) YT2MD
	// SetURL sets the YouTube URL to process
	SetURL(url string) YT2MD
}

// ProcessedVideoData represents the processed data ready for template use
type VideoData struct {
	Title       string
	Date        string
	VideoID     string
	VideoURL    string
	ChannelName string
	ChannelURL  string
	Image       string
	Summary     string
	Description string
	Slug        string
}

// yt2md is the implementation of the YT2MD interface
type yt2md struct {
	client     internal.YouTubeClient
	template   string
	outputFile string
	videoData  *VideoData
	url        string
	apiKey     string
}

// New creates a new YT2MD instance
func New() YT2MD {
	return &yt2md{
		videoData: &VideoData{},
	}
}

// SetAPIKey sets the YouTube API key
func (y *yt2md) SetAPIKey(key string) YT2MD {
	y.apiKey = key
	return y
}

// SetURL sets the YouTube URL to process
func (y *yt2md) SetURL(url string) YT2MD {
	y.url = url
	return y
}

// SetOutputFilename sets the output filename path
func (y *yt2md) SetOutputFilename(path string) YT2MD {
	y.outputFile = path
	return y
}

// Convert processes the YouTube URL and generates markdown content
func (y *yt2md) Convert() error {
	if y.url == "" {
		return fmt.Errorf("URL is required")
	}
	if y.apiKey == "" {
		return fmt.Errorf("API key is required")
	}

	// Initialize YouTube client only when needed
	y.client = internal.NewYouTubeClient(y.apiKey)

	videoID, err := extractVideoID(y.url)
	if err != nil {
		return fmt.Errorf("failed to extract video ID: %w", err)
	}

	data, err := y.client.GetVideoData(videoID)
	if err != nil {
		return fmt.Errorf("failed to get video data: %w", err)
	}

	// Process the data for template
	y.videoData = y.processVideoData(data)

	// If no output file specified, create one from the title
	if y.outputFile == "" {
		y.outputFile = fmt.Sprintf("%s.md", y.videoData.Slug)
	}

	// Ensure the output directory exists
	if err := os.MkdirAll(filepath.Dir(y.outputFile), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate the markdown content
	content := y.generateMarkdown(y.videoData)
	if err := os.WriteFile(y.outputFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// truncateText truncates text to maxLength while preserving whole words
func truncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}

	// Find the last space before maxLength
	lastSpace := strings.LastIndex(text[:maxLength], " ")
	if lastSpace == -1 {
		return text[:maxLength] + "..."
	}

	return text[:lastSpace] + "..."
}

// processVideoData processes the raw video data for template use
func (y *yt2md) processVideoData(data *internal.YouTubeData) *VideoData {
	// Parse and format the date
	publishedAt, _ := time.Parse(time.RFC3339, data.Date)
	formattedDate := publishedAt.Format("2006-01-02")

	// Generate URLs
	videoURL := fmt.Sprintf("https://www.youtube.com/watch?v=%s", data.VideoID)
	channelURL := fmt.Sprintf("https://www.youtube.com/channel/%s", data.ChannelID)

	// Generate slug
	videoSlug := slug.Make(data.Title)

	// Truncate summary for frontmatter
	truncatedSummary := truncateText(data.Description, 160)

	return &VideoData{
		Title:       data.Title,
		Date:        formattedDate,
		VideoID:     data.VideoID,
		VideoURL:    videoURL,
		ChannelName: data.ChannelName,
		ChannelURL:  channelURL,
		Image:       data.Image,
		Summary:     truncatedSummary,
		Description: data.Description,
		Slug:        videoSlug,
	}
}

// generateMarkdown creates the markdown content with frontmatter
func (y *yt2md) generateMarkdown(data *VideoData) string {
	tmpl, err := template.New("markdown").Parse(markdownTemplate)
	if err != nil {
		// In a real application, we might want to handle this error differently
		return fmt.Sprintf("Error parsing template: %v", err)
	}

	var content strings.Builder
	if err := tmpl.Execute(&content, struct {
		Title       string
		Date        string
		DateAdded   string
		VideoID     string
		VideoURL    string
		ChannelName string
		ChannelURL  string
		Image       string
		Summary     string
		Description string
		Slug        string
	}{
		Title:       data.Title,
		Date:        data.Date,
		DateAdded:   time.Now().Format("2006-01-02"),
		VideoID:     data.VideoID,
		VideoURL:    data.VideoURL,
		ChannelName: data.ChannelName,
		ChannelURL:  data.ChannelURL,
		Image:       data.Image,
		Summary:     data.Summary,
		Description: data.Description,
		Slug:        data.Slug,
	}); err != nil {
		return fmt.Sprintf("Error executing template: %v", err)
	}

	return content.String()
}

// extractVideoID extracts the video ID from various YouTube URL formats
func extractVideoID(url string) (string, error) {
	// Handle different YouTube URL formats
	patterns := []string{
		`(?:youtube\.com\/watch\?v=|youtu\.be\/|youtube\.com\/embed\/)([^"&?\/\s]{11})`,
	}

	for _, pattern := range patterns {
		matches := regexp.MustCompile(pattern).FindStringSubmatch(url)
		if len(matches) > 1 {
			return matches[1], nil
		}
	}

	return "", fmt.Errorf("invalid YouTube URL format")
}

// GetVideoData returns the processed video data
func (y *yt2md) GetVideoData() *VideoData {
	return y.videoData
}
