package yt2md

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/djensen47/go-yt2md/internal"
	"github.com/gosimple/slug"

	gen "github.com/google/generative-ai-go/genai"

	"google.golang.org/api/option"
	"google.golang.org/genai"
)

const markdownTemplate = `---
title: "{{.Title}}"
date: "{{.Date}}"
date_added: "{{.DateAdded}}"
video_id: "{{.VideoID}}"
video_url: "{{.VideoURL}}"
channel_name: "{{.ChannelName}}"
channel_url: "{{.ChannelURL}}"
channel_slug: "{{.ChannelSlug}}"
channel_description: "{{.ChannelDescription}}"
image: "{{.Image}}"
summary: "{{.Summary}}"
slug: "{{.Slug}}"
---

{{.Description}}

Watch the video on [YouTube]({{.VideoURL}})`

const geminiPrompt = `
You are a helpful assistant that summarizes YouTube videos when provided with a URL and title from a YouTube video. Be sure to use Google search to enhance your response.

For the following video, provide two summaries of the video.
Video:
- URL: https://www.youtube.com/watch?v=b94E3ahrDj4
- Title: Axis and Allies 2024 World Championships - Semi Final 2

The response should be in markdown format.

First summary:
- Short summary of the video no more than 150-160 characters.
- Text only with no special formatting
- The heading should be "# Short Summary"

Second summary:
- Detailed summary of the video no more than 300 words
- Include the main points of the video and interesting details
- Markdown formatting is allowed
- No footnote links
- If the video has a host or commentators or guests, be sure to mention their names
- If the video is a tournament or event, be sure to mention the name of the event
- If the video involved a specific game, be sure to mention the name of the game
- The heading should be "# Detailed Summary"


`

const geminiPrompt2 = `
You are a helpful assistant that summarizes YouTube videos when provided with a URL and title from a YouTube video.

For the following video, provide two summaries of the video.
Video:
- URL: {{ .URL }}
- Title: {{ .Title }}

The response should be in json format.

First summary:
- Short summary of the video no more than 150-160 characters.
- Text only with no special formatting
- The field name should be "shortSummary"

Second summary:
- Detailed summary of the video no more than 300 words
- Include the main points of the video and interesting details
- Markdown formatting is allowed
- No footnote links
- If the video has a host or commentators or guests, be sure to mention their names
- If the video is a tournament or event, be sure to mention the name of the event
- If the video involved a specific game, be sure to mention the name of the game
- The field name should be "detailedSummary"
`

// YT2MD is the main interface for the YouTube to Markdown converter
type YT2MD interface {
	// Convert processes the YouTube URL and generates markdown content
	Convert() error
	// GetVideoData returns the processed video data
	GetVideoData() *VideoData
	// SetYouTubeAPIKey sets the YouTube API key
	SetYouTubeAPIKey(key string) YT2MD
	// SetGeminiAPIKey sets the Gemini API key
	SetGeminiAPIKey(key string) YT2MD
	// SetOutputFilename sets the output filename path
	SetOutputFilename(path string) YT2MD
	// SetURL sets the YouTube URL to process
	SetURL(url string) YT2MD
}

// ProcessedVideoData represents the processed data ready for template use
type VideoData struct {
	Title              string
	Date               string
	VideoID            string
	VideoURL           string
	ChannelName        string
	ChannelURL         string
	ChannelSlug        string
	ChannelDescription string
	Image              string
	Summary            string
	Description        string
	Slug               string
}

// yt2md is the implementation of the YT2MD interface
type yt2md struct {
	client        internal.YouTubeClient
	outputFile    string
	videoData     *VideoData
	url           string
	youTubeApiKey string
	geminiApiKey  string
}

// New creates a new YT2MD instance
func New() YT2MD {
	return &yt2md{
		videoData: &VideoData{},
	}
}

// SetYouTubeAPIKey sets the YouTube API key
func (y *yt2md) SetYouTubeAPIKey(key string) YT2MD {
	y.youTubeApiKey = key
	return y
}

// SetGeminiAPIKey sets the Gemini API key
func (y *yt2md) SetGeminiAPIKey(key string) YT2MD {
	y.geminiApiKey = key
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

	if y.youTubeApiKey == "" {
		return fmt.Errorf("YouTube API key is required")
	}

	// Initialize YouTube client only when needed
	y.client = internal.NewYouTubeClient(y.youTubeApiKey)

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

	// If no output file specified, create one from the title in the channel slug directory
	if y.outputFile == "" {
		// Create the channel directory path
		channelDir := y.videoData.ChannelSlug
		// Create the full output path including the channel directory
		y.outputFile = filepath.Join(channelDir, fmt.Sprintf("%s.md", y.videoData.Slug))
	}

	// Ensure the output directory exists (including channel subdirectory)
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

	// Generate slugs
	videoSlug := slug.Make(data.Title)
	channelSlug := slug.Make(data.ChannelName)

	// Truncate summary for frontmatter
	truncatedSummary := truncateText(data.Description, 160)

	return &VideoData{
		Title:              data.Title,
		Date:               formattedDate,
		VideoID:            data.VideoID,
		VideoURL:           videoURL,
		ChannelName:        data.ChannelName,
		ChannelURL:         channelURL,
		ChannelSlug:        channelSlug,
		ChannelDescription: data.ChannelDescription,
		Image:              data.Image,
		Summary:            truncatedSummary,
		Description:        data.Description,
		Slug:               videoSlug,
	}
}

func (y *yt2md) generateSummaries(url string, title string) (longSummary string, shortSummary string, err error) {
	// merge the url and title into the prompt using golang template
	tmpl, err := template.New("prompt").Parse(geminiPrompt2)
	if err != nil {
		return "", "", fmt.Errorf("error parsing template: %w", err)
	}

	var prompt strings.Builder
	tmpl.Execute(&prompt, map[string]string{"URL": url, "Title": title})

	if y.geminiApiKey == "" {
		return "", "", fmt.Errorf("gemini API key is required")
	}

	strResult, err := y.genAIRequest(prompt.String())
	if err != nil {
		return "", "", fmt.Errorf("error generating content: %w", err)
	}

	strResult = strings.TrimSpace(strResult)
	// check if the response starts with "```json" and ends with "```"
	// if it does, remove the ```json and ```, but trim the whitespace first
	if strings.HasPrefix(strResult, "```json") && strings.HasSuffix(strResult, "```") {
		strResult = strResult[len("```json") : len(strResult)-len("```")]
	}
	strResult = strings.TrimSpace(strResult)

	fmt.Println(strResult)

	// parse the result as json object with 2 fields: shortSummary and detailedSummary
	var resultObj map[string]string
	if err := json.Unmarshal([]byte(strResult), &resultObj); err != nil {
		return "", "", fmt.Errorf("error unmarshalling result: %w", err)
	}

	return resultObj["shortSummary"], resultObj["detailedSummary"], nil
}

func (y *yt2md) genAIRequest(prompt string) (string, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  y.geminiApiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", fmt.Errorf("error creating client: %w", err)
	}

	modelName := "gemini-1.5-flash"
	temperature := float32(1.0)
	topK := float32(40.0)
	topP := float32(0.95)
	maxOutputTokens := int32(8192)

	config := &genai.GenerateContentConfig{
		Temperature:     &temperature,
		TopK:            &topK,
		TopP:            &topP,
		MaxOutputTokens: maxOutputTokens,
		Tools: []*genai.Tool{
			{GoogleSearchRetrieval: &genai.GoogleSearchRetrieval{}},
		},
	}

	contents := genai.Text(prompt)
	resp, err := client.Models.GenerateContent(ctx, modelName, contents, config)
	if err != nil {
		return "", fmt.Errorf("error generating content: %w", err)
	}

	strResult := strings.TrimSpace(resp.Text())
	/*
		var strResult strings.Builder
		for result, err := range client.Models.GenerateContentStream(
			ctx,
			modelName,
			contents,
			config,
		) {
			if err != nil {
				return "", fmt.Errorf("error generating content: %w", err)
			}
			strResult.WriteString(result.Text())
		}
	*/
	return strResult, nil
}

func (y *yt2md) genAIRequest2(prompt string) (string, error) {
	ctx := context.Background()
	client, err := gen.NewClient(ctx, option.WithAPIKey(y.geminiApiKey))
	if err != nil {
		return "", fmt.Errorf("error creating client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-1.5-flash-8b")
	model.SetTemperature(1)
	model.SetTopK(40)
	model.SetTopP(0.95)
	model.SetMaxOutputTokens(8192)
	model.ResponseMIMEType = "text/plain"
	model.Tools = []*gen.Tool{
		// {GoogleSearch: &gen.GoogleSearch{}},
	}

	session := model.StartChat()
	session.History = []*gen.Content{}

	resp, err := session.SendMessage(ctx, gen.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("error sending message: %w", err)
	}

	var result strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(gen.Text); ok {
			result.WriteString(string(text))
		}
	}
	return result.String(), nil
}

// generateMarkdown creates the markdown content with frontmatter
func (y *yt2md) generateMarkdown(data *VideoData) string {
	tmpl, err := template.New("markdown").Parse(markdownTemplate)
	if err != nil {
		// In a real application, we might want to handle this error differently
		return fmt.Sprintf("Error parsing template: %v", err)
	}

	shortSummary, detailedSummary, err := y.generateSummaries(y.url, data.Title)
	if err != nil {
		return fmt.Sprintf("Error generating summaries: %v", err)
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
		Summary:     shortSummary,
		Description: detailedSummary,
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
