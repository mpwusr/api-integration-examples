package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ShopifyClient struct {
	StoreURL    string
	AccessToken string
	HTTPClient  *http.Client
}

type ShopifyProduct struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Vendor string `json:"vendor"`
}

type shopifyProductsResp struct {
	Products []ShopifyProduct `json:"products"`
}

type shopifyProductResp struct {
	Product ShopifyProduct `json:"product"`
}

func NewShopifyClient(storeURL, accessToken string) *ShopifyClient {
	return &ShopifyClient{
		StoreURL:    storeURL,
		AccessToken: accessToken,
		HTTPClient:  &http.Client{},
	}
}

func (c *ShopifyClient) doGet(path string) (*http.Response, error) {
	url := fmt.Sprintf("%s/admin/api/2024-01%s", c.StoreURL, path)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Shopify-Access-Token", c.AccessToken)
	return c.HTTPClient.Do(req)
}

func (c *ShopifyClient) ListProducts(limit int) ([]ShopifyProduct, error) {
	resp, err := c.doGet(fmt.Sprintf("/products.json?limit=%d", limit))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result shopifyProductsResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Products, nil
}

func (c *ShopifyClient) GetProduct(productID int64) (*ShopifyProduct, error) {
	resp, err := c.doGet(fmt.Sprintf("/products/%d.json", productID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result shopifyProductResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result.Product, nil
}

func (c *ShopifyClient) ListOrders(limit int) ([]json.RawMessage, error) {
	resp, err := c.doGet(fmt.Sprintf("/orders.json?limit=%d&status=any", limit))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Orders []json.RawMessage `json:"orders"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Orders, nil
}
