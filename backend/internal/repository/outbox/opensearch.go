package outbox

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
)

type OpenSearchIndexer struct {
	baseURL string
	client  *http.Client
}

func NewOpenSearchIndexer(baseURL string) *OpenSearchIndexer {
	return &OpenSearchIndexer{baseURL: baseURL, client: http.DefaultClient}
}

func (i *OpenSearchIndexer) EnsureIndex(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, i.baseURL+"/products", bytes.NewReader([]byte(`{
		"settings": {"index": {"number_of_shards": 1, "number_of_replicas": 0}},
		"mappings": {"properties": {"name": {"type": "text"}, "sku": {"type": "keyword"}, "tenantId": {"type": "keyword"}}}
	}`)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := i.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 && res.StatusCode != http.StatusBadRequest {
		return fmt.Errorf("create index: %s", res.Status)
	}
	return nil
}

func (i *OpenSearchIndexer) Index(ctx context.Context, record Record) error {
	if record.EventType != "product.created" {
		return nil
	}
	var payload map[string]any
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	body, err := json.Marshal(payload, json.Deterministic(true), jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/products/_doc/%s", i.baseURL, record.AggregateID.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := i.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return fmt.Errorf("index document: %s", res.Status)
	}
	return nil
}
