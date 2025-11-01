package llmClient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"wmkahnlein/financial_advisor/internal/models"
)

type Client struct {
	LLMUrl     string
	HTTPClient *http.Client
}

func (c *Client) doRequest(req *http.Request) ([]byte, error) {
	req.Header.Set("Content-Type", "application/json")

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	statusOK := res.StatusCode >= 200 && res.StatusCode < 300
	if !statusOK {
		return nil, fmt.Errorf("status: %d, body: %s", res.StatusCode, body)
	}

	return body, err
}

func (c *Client) Ask(prompt *models.LLMQuestionMeta) ([]byte, error) {
	requestBody, err := json.Marshal(prompt)
	if err != nil {
		return nil, err
	}

	fmt.Printf("Sending request to LLM: %s\n", string(requestBody))

	apiEndpoint := fmt.Sprintf("%s/v1/chat/completions", c.LLMUrl)
	req, err := http.NewRequest("POST", apiEndpoint, strings.NewReader(string(requestBody)))
	if err != nil {
		return nil, err
	}

	response, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	return response, nil
}
