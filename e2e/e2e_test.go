//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalGateways(t *testing.T) {
	createBody := []byte(`{"sku":"sku-e2e","name":"e2e","priceCents":"100","currency":"JPY"}`)
	createRes := do(t, http.MethodPost, "http://localhost:8080/v1/products", "est_acme_local_secret_key", createBody)
	defer createRes.Body.Close()
	require.Equal(t, http.StatusOK, createRes.StatusCode)
	var created struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.UnmarshalDecode(jsontext.NewDecoder(createRes.Body), &created))
	require.NotEmpty(t, created.ID)

	getRes := do(t, http.MethodGet, "http://localhost:8080/v1/products/"+created.ID, "est_acme_local_secret_key", nil)
	defer getRes.Body.Close()
	assert.Equal(t, http.StatusOK, getRes.StatusCode)

	acmeBody := []byte(`{"item_code":"sku-e2e-acme","title":"acme","yen":200}`)
	acmeRes := do(t, http.MethodPost, "http://localhost:8081/items", "est_acme_local_secret_key", acmeBody)
	defer acmeRes.Body.Close()
	assert.Equal(t, http.StatusOK, acmeRes.StatusCode)

	deniedBody := []byte(`{"item_code":"x","title":"nope","yen":1}`)
	deniedRes := do(t, http.MethodPost, "http://localhost:8081/items", "est_other_local_secret_key", deniedBody)
	defer deniedRes.Body.Close()
	assert.Equal(t, http.StatusForbidden, deniedRes.StatusCode)
}

func do(t *testing.T, method, url, token string, body []byte) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return res
}
