package jsonplaceholder

import (
	"bytes"

	config "employee-ticket-api/internal/configs"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"
)

type CreatePostRequest struct {
	Data struct {
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"data"`
}

type CreatePostResponse struct {
	ID int `json:"id"`
}

type AdapterImpl struct {
	client  *http.Client
	baseURL string
	path    string
}

func NewAdapter(cfg config.Config) *AdapterImpl {
	timeout, err := strconv.Atoi(cfg.Get("JSON_ADAPTER_TIMEOUT"))
	if err != nil || timeout <= 0 {
		timeout = 5000
	}

	return &AdapterImpl{
		client: &http.Client{
			Timeout: time.Duration(timeout) * time.Millisecond,
		},
		baseURL: cfg.Get("JSON_ADAPTER_URL"),
		path:    cfg.Get("JSON_ADAPTER_PATH"),
	}
}

func (a *AdapterImpl) CreatePost(payload CreatePostRequest) (CreatePostResponse, error) {
	url := a.baseURL + a.path
	log.Debug().Str("url", url).Msg("[JSONPLACEHOLDER ADAPTER] Sending POST request")
	body, err := json.Marshal(payload)
	if err != nil {
		log.Error().
			Err(err).
			Msg("[JSONPLACEHOLDER ADAPTER] Failed to marshal payload")
		return CreatePostResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		log.Error().
			Err(err).
			Msg("[JSONPLACEHOLDER ADAPTER] Failed to create request")
		return CreatePostResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	httpRes, err := a.client.Do(req)
	log.Debug().Int("status", httpRes.StatusCode).Msg("[JSONPLACEHOLDER ADAPTER] Response received")
	if err != nil {
		log.Error().
			Err(err).
			Msg("[JSONPLACEHOLDER ADAPTER] Failed to send request")
		return CreatePostResponse{}, err
	}
	defer httpRes.Body.Close()

	if httpRes.StatusCode != http.StatusCreated {
		log.Error().
			Err(fmt.Errorf("unexpected status code: %d", httpRes.StatusCode)).
			Msg("[JSONPLACEHOLDER ADAPTER] Unexpected status code")
		return CreatePostResponse{}, fmt.Errorf(
			"unexpected status code: %d", httpRes.StatusCode,
		)
	}

	var response CreatePostResponse

	decoder := json.NewDecoder(httpRes.Body)

	if err := decoder.Decode(&response); err != nil {
		log.Error().
			Err(err).
			Msg("[JSONPLACEHOLDER ADAPTER] Failed to decode response")
		return CreatePostResponse{}, err
	}

	return response, nil
}
