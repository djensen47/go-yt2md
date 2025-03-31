package internal

import (
	"encoding/json"
	"fmt"

	"github.com/go-resty/resty/v2"
)

// YouTubeClient interface defines the contract for YouTube API operations
type YouTubeClient interface {
	GetVideoData(videoID string) (*YouTubeData, error)
}

// YouTubeClientImpl implements the YouTubeClient interface
type youTubeClientImpl struct {
	client  *resty.Client
	apiKey  string
	baseURL string
}

// YouTubeData represents the raw data retrieved from YouTube API
type YouTubeData struct {
	Title       string
	Date        string
	VideoID     string
	ChannelID   string
	ChannelName string
	Image       string
	Description string
}

// NewYouTubeClient creates a new YouTube client instance
func NewYouTubeClient(apiKey string) YouTubeClient {
	client := resty.New()
	return &youTubeClientImpl{
		client:  client,
		apiKey:  apiKey,
		baseURL: "https://www.googleapis.com/youtube/v3",
	}
}

// GetVideoData retrieves video data from YouTube API
func (c *youTubeClientImpl) GetVideoData(videoID string) (*YouTubeData, error) {
	url := fmt.Sprintf("%s/videos", c.baseURL)
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"part": "snippet",
			"id":   videoID,
			"key":  c.apiKey,
		}).
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to make API request: %w", err)
	}

	var result struct {
		Items []struct {
			Snippet struct {
				Title        string `json:"title"`
				PublishedAt  string `json:"publishedAt"`
				ChannelTitle string `json:"channelTitle"`
				ChannelID    string `json:"channelId"`
				Thumbnails   struct {
					High struct {
						URL string `json:"url"`
					} `json:"high"`
				} `json:"thumbnails"`
				Description string `json:"description"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("no video found with ID: %s", videoID)
	}

	item := result.Items[0]
	snippet := item.Snippet

	return &YouTubeData{
		Title:       snippet.Title,
		Date:        snippet.PublishedAt,
		VideoID:     videoID,
		ChannelName: snippet.ChannelTitle,
		ChannelID:   snippet.ChannelID,
		Image:       snippet.Thumbnails.High.URL,
		Description: snippet.Description,
	}, nil
}
