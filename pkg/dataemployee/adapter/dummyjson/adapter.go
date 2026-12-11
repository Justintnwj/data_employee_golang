package dummyjsonadapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	config "employee-ticket-api/internal/configs"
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

	body, err := json.Marshal(payload)
	if err != nil {
		return CreatePostProductResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return CreatePostProductResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	httpRes, err := a.client.Do(req)
	if err != nil {
		return CreatePostProductResponse{}, err
	}
	defer httpRes.Body.Close()

	if httpRes.StatusCode != http.StatusCreated {
		return CreatePostProductResponse{}, fmt.Errorf(
			"unexpected status code: %d", httpRes.StatusCode,
		)
	}

	var response CreatePostProductResponse

	decoder := json.NewDecoder(httpRes.Body)

	if err := decoder.Decode(&response); err != nil {
		return CreatePostProductResponse{}, err
	}

	return response, nil
}

func (a *AdapterImpl) GetProduct(id int) (GetProductResponse, error) {
	url := fmt.Sprintf("%s%s/%d", a.baseURL, a.getProductPath, id)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return GetProductResponse{}, err
	}

	httpRes, err := a.client.Do(req)
	if err != nil {
		return GetProductResponse{}, err
	}
	defer httpRes.Body.Close()

	if httpRes.StatusCode != http.StatusOK {
		return GetProductResponse{}, fmt.Errorf(
			"unexpected status code: %d", httpRes.StatusCode,
		)
	}

	var response GetProductResponse

	decoder := json.NewDecoder(httpRes.Body)
	if err := decoder.Decode(&response); err != nil {
		return GetProductResponse{}, err
	}

	return response, nil
}
