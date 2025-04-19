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
	Title              string
	Date               string
	VideoID            string
	ChannelID          string
	ChannelName        string
	ChannelDescription string
	Image              string
	Description        string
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
	// First get the video data
	videoURL := fmt.Sprintf("%s/videos", c.baseURL)
	videoResp, err := c.client.R().
		SetQueryParams(map[string]string{
			"part": "snippet",
			"id":   videoID,
			"key":  c.apiKey,
		}).
		Get(videoURL)

	if err != nil {
		return nil, fmt.Errorf("failed to make video API request: %w", err)
	}

	var videoResult struct {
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

	if err := json.Unmarshal(videoResp.Body(), &videoResult); err != nil {
		return nil, fmt.Errorf("failed to parse video API response: %w", err)
	}

	if len(videoResult.Items) == 0 {
		return nil, fmt.Errorf("no video found with ID: %s", videoID)
	}

	item := videoResult.Items[0]
	snippet := item.Snippet

	// Now get the channel data
	channelURL := fmt.Sprintf("%s/channels", c.baseURL)
	channelResp, err := c.client.R().
		SetQueryParams(map[string]string{
			"part": "snippet",
			"id":   snippet.ChannelID,
			"key":  c.apiKey,
		}).
		Get(channelURL)

	if err != nil {
		return nil, fmt.Errorf("failed to make channel API request: %w", err)
	}

	var channelResult struct {
		Items []struct {
			Snippet struct {
				Description string `json:"description"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.Unmarshal(channelResp.Body(), &channelResult); err != nil {
		return nil, fmt.Errorf("failed to parse channel API response: %w", err)
	}

	if len(channelResult.Items) == 0 {
		return nil, fmt.Errorf("no channel found with ID: %s", snippet.ChannelID)
	}

	return &YouTubeData{
		Title:              snippet.Title,
		Date:               snippet.PublishedAt,
		VideoID:            videoID,
		ChannelName:        snippet.ChannelTitle,
		ChannelID:          snippet.ChannelID,
		ChannelDescription: channelResult.Items[0].Snippet.Description,
		Image:              snippet.Thumbnails.High.URL,
		Description:        snippet.Description,
	}, nil
}
