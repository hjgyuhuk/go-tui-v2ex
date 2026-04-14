package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	BaseURL = "https://www.v2ex.com/api/v2"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Client is a V2EX API client
type Client struct {
	httpClient *http.Client
	token      string
}

// NewClient creates a new V2EX API client
func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		token: token,
	}
}

// SetToken sets the API token
func (c *Client) SetToken(token string) {
	c.token = token
}

// doRequest performs an HTTP request and decodes the response
func (c *Client) doRequest(method, url string) ([]byte, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

// GetMember gets the current user's profile
func (c *Client) GetMember() (*Member, error) {
	body, err := c.doRequest("GET", BaseURL+"/member")
	if err != nil {
		return nil, err
	}

	var member Member
	if err := json.Unmarshal(body, &member); err != nil {
		return nil, fmt.Errorf("failed to unmarshal member: %w", err)
	}

	return &member, nil
}

// GetNode gets a node by name
func (c *Client) GetNode(nodeName string) (*Node, error) {
	body, err := c.doRequest("GET", fmt.Sprintf("%s/nodes/%s", BaseURL, nodeName))
	if err != nil {
		return nil, err
	}

	var node Node
	if err := json.Unmarshal(body, &node); err != nil {
		return nil, fmt.Errorf("failed to unmarshal node: %w", err)
	}

	return &node, nil
}

// GetNodeTopics gets topics for a node with pagination
func (c *Client) GetNodeTopics(nodeName string, page int) ([]*TopicListItem, error) {
	url := fmt.Sprintf("%s/nodes/%s/topics?p=%d", BaseURL, nodeName, page)
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	// V2EX API 2.0 returns: {"success": true, "message": "...", "result": [...]}
	var responseWrapper struct {
		Success bool             `json:"success"`
		Message string           `json:"message"`
		Result  []*TopicListItem `json:"result"`
	}

	if err := json.Unmarshal(body, &responseWrapper); err != nil {
		return nil, fmt.Errorf("failed to unmarshal topics: %w", err)
	}

	if !responseWrapper.Success {
		return nil, fmt.Errorf("API error: %s", responseWrapper.Message)
	}

	return responseWrapper.Result, nil
}

// GetTopic gets a topic by ID
func (c *Client) GetTopic(topicID int) (*Topic, error) {
	body, err := c.doRequest("GET", fmt.Sprintf("%s/topics/%d", BaseURL, topicID))
	if err != nil {
		return nil, err
	}

	// V2EX API 2.0 returns: {"success": true, "message": "...", "result": {...}}
	var responseWrapper struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Result  *Topic `json:"result"`
	}

	if err := json.Unmarshal(body, &responseWrapper); err != nil {
		return nil, fmt.Errorf("failed to unmarshal topic: %w", err)
	}

	if !responseWrapper.Success {
		return nil, fmt.Errorf("API error: %s", responseWrapper.Message)
	}

	return responseWrapper.Result, nil
}

// GetTopicReplies gets replies for a topic with pagination
func (c *Client) GetTopicReplies(topicID int, page int) ([]*Reply, error) {
	url := fmt.Sprintf("%s/topics/%d/replies?p=%d", BaseURL, topicID, page)
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	// V2EX API 2.0 returns: {"success": true, "message": "...", "result": [...]}
	var responseWrapper struct {
		Success bool     `json:"success"`
		Message string   `json:"message"`
		Result  []*Reply `json:"result"`
	}

	if err := json.Unmarshal(body, &responseWrapper); err != nil {
		return nil, fmt.Errorf("failed to unmarshal replies: %w", err)
	}

	if !responseWrapper.Success {
		return nil, fmt.Errorf("API error: %s", responseWrapper.Message)
	}

	return responseWrapper.Result, nil
}

// GetNotifications gets the latest notifications
func (c *Client) GetNotifications(page int) ([]*Notification, error) {
	url := fmt.Sprintf("%s/notifications?p=%d", BaseURL, page)
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	var notifications []*Notification
	if err := json.Unmarshal(body, &notifications); err != nil {
		return nil, fmt.Errorf("failed to unmarshal notifications: %w", err)
	}

	return notifications, nil
}

// GetHotTopics gets hot topics (v1 API - no pagination support)
func (c *Client) GetHotTopics() ([]*TopicListItem, error) {
	url := "https://www.v2ex.com/api/topics/hot.json"
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	var topics []*TopicListItem
	if err := json.Unmarshal(body, &topics); err != nil {
		return nil, fmt.Errorf("failed to unmarshal topics: %w", err)
	}

	return topics, nil
}

// GetLatestTopics gets latest topics (v1 API - no pagination support)
func (c *Client) GetLatestTopics() ([]*TopicListItem, error) {
	url := "https://www.v2ex.com/api/topics/latest.json"
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	var topics []*TopicListItem
	if err := json.Unmarshal(body, &topics); err != nil {
		return nil, fmt.Errorf("failed to unmarshal topics: %w", err)
	}

	return topics, nil
}

// GetNodesList gets all nodes list (v1 API)
func (c *Client) GetNodesList() (map[string][]*Node, error) {
	url := fmt.Sprintf("https://www.v2ex.com/api/nodes/list.json")
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	// V1 API returns map of category -> nodes directly
	var nodes map[string][]*Node
	if err := json.Unmarshal(body, &nodes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal nodes: %w", err)
	}

	return nodes, nil
}

// GetNodeInfo gets node info by name (v1 API)
func (c *Client) GetNodeInfo(nodeName string) (*Node, error) {
	url := fmt.Sprintf("https://www.v2ex.com/api/nodes/show.json?name=%s", nodeName)
	body, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}

	// V1 API returns node directly
	var node Node
	if err := json.Unmarshal(body, &node); err != nil {
		return nil, fmt.Errorf("failed to unmarshal node: %w", err)
	}

	return &node, nil
}
