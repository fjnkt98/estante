package observability

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func WrapHTTP(service string, next http.Handler) http.Handler {
	return otelhttp.NewHandler(next, service)
}
