package dummyjsonadapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	config "employee-ticket-api/internal/configs"

	"github.com/rs/zerolog/log"
)

type CreatePostProductRequest struct {
	Ticket struct {
		OwnerID int    `json:"owner_id"`
		Issue   string `json:"issue"`
	} `json:"ticket"`
}

type CreatePostProductResponse struct {
	ID int `json:"id"`
}

type GetProductResponse struct {
	ID                 int     `json:"id"`
	Title              string  `json:"title"`
	Description        string  `json:"description"`
	Category           string  `json:"category"`
	Price              float64 `json:"price"`
	DiscountPercentage float64 `json:"discountPercentage"`
	Rating             float64 `json:"rating"`
	Stock              int     `json:"stock"`
}

type AdapterImpl struct {
	client            *http.Client
	baseURL           string
	createProductPath string
	getProductPath    string
}

func NewAdapter(cfg config.Config) *AdapterImpl {
	timeout, err := strconv.Atoi(cfg.Get("DUMMY_ADAPTER_TIMEOUT"))
	if err != nil || timeout <= 0 {
		timeout = 5000
	}

	return &AdapterImpl{
		client: &http.Client{
			Timeout: time.Duration(timeout) * time.Millisecond,
		},
		baseURL:           cfg.Get("DUMMY_ADAPTER_URL"),
		createProductPath: cfg.Get("DUMMY_ADAPTER_PATH_PRODUCTS"),
		getProductPath:    cfg.Get("DUMMY_ADAPTER_PATH_GET_PRODUCTS"),
	}
}

func (a *AdapterImpl) CreatePost(payload CreatePostProductRequest) (CreatePostProductResponse, error) {
	url := a.baseURL + a.createProductPath
	log.Debug().Str("url", url).Msg("[DummyJsonAdapter] Sending POST request")
	body, err := json.Marshal(payload)
	if err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to marshal payload")
		return CreatePostProductResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to create request")
		return CreatePostProductResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	httpRes, err := a.client.Do(req)
	log.Debug().Int("status", httpRes.StatusCode).Msg("[DummyJsonAdapter] Response received")
	if err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to send request")
		return CreatePostProductResponse{}, err
	}
	defer httpRes.Body.Close()

	if httpRes.StatusCode != http.StatusCreated {
		log.Error().
			Err(fmt.Errorf("unexpected status code: %d", httpRes.StatusCode)).
			Msg("[DummyJsonAdapter] Unexpected status code")
		return CreatePostProductResponse{}, fmt.Errorf(
			"unexpected status code: %d", httpRes.StatusCode,
		)
	}

	var response CreatePostProductResponse

	decoder := json.NewDecoder(httpRes.Body)

	if err := decoder.Decode(&response); err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to decode response")
		return CreatePostProductResponse{}, err
	}

	return response, nil
}

func (a *AdapterImpl) GetProduct(id int) (GetProductResponse, error) {
	path := strings.Replace(a.getProductPath, ":ticketId", strconv.Itoa(id), 1)
	url := fmt.Sprintf("%s%s", a.baseURL, path)
	log.Debug().Str("url", url).Msg("[DummyJsonAdapter] Sending GET request")
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to create request")
		return GetProductResponse{}, err
	}

	httpRes, err := a.client.Do(req)
	log.Debug().Int("status", httpRes.StatusCode).Msg("[DummyJsonAdapter] Response received")
	if err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to send request")
		return GetProductResponse{}, err
	}
	defer httpRes.Body.Close()

	if httpRes.StatusCode != http.StatusOK {
		log.Error().
			Err(fmt.Errorf("unexpected status code: %d", httpRes.StatusCode)).
			Msg("[DummyJsonAdapter] Unexpected status code")
		return GetProductResponse{}, fmt.Errorf(
			"unexpected status code: %d", httpRes.StatusCode,
		)
	}

	var response GetProductResponse

	decoder := json.NewDecoder(httpRes.Body)
	if err := decoder.Decode(&response); err != nil {
		log.Error().
			Err(err).
			Msg("[DummyJsonAdapter] Failed to decode response")
		return GetProductResponse{}, err
	}

	return response, nil
}
