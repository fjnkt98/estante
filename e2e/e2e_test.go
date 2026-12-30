//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestLocalGateways(t *testing.T) {
	createBody := []byte(`{"sku":"sku-e2e","name":"e2e","priceCents":"100","currency":"JPY"}`)
	createRes := do(t, http.MethodPost, "http://localhost:8080/v1/products", "est_acme_local_secret_key", createBody)
	defer createRes.Body.Close()
	if createRes.StatusCode != http.StatusOK {
		t.Fatalf("create product status %d", createRes.StatusCode)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(createRes.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" {
		t.Fatal("create product returned an empty id")
	}

	getRes := do(t, http.MethodGet, "http://localhost:8080/v1/products/"+created.ID, "est_acme_local_secret_key", nil)
	defer getRes.Body.Close()
	if getRes.StatusCode != http.StatusOK {
		t.Fatalf("get product status %d", getRes.StatusCode)
	}

	acmeBody := []byte(`{"item_code":"sku-e2e-acme","title":"acme","yen":200}`)
	acmeRes := do(t, http.MethodPost, "http://localhost:8081/items", "est_acme_local_secret_key", acmeBody)
	defer acmeRes.Body.Close()
	if acmeRes.StatusCode != http.StatusOK {
		t.Fatalf("acme create status %d", acmeRes.StatusCode)
	}

	deniedBody := []byte(`{"item_code":"x","title":"nope","yen":1}`)
	deniedRes := do(t, http.MethodPost, "http://localhost:8081/items", "est_other_local_secret_key", deniedBody)
	defer deniedRes.Body.Close()
	if deniedRes.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-tenant status %d, want 403", deniedRes.StatusCode)
	}
}

func do(t *testing.T, method, url, token string, body []byte) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
