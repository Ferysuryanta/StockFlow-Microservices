package handler

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func TestMiddlewareRecoversFromPanic(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	rec := do(t, toMux(Middleware(mux)), http.MethodGet, "/boom", "")
	assertJSONError(t, rec, http.StatusInternalServerError)
}

func TestMiddlewareRejectsOversizedBody(t *testing.T) {
	mux := newMux(&fakeProductRepository{}, &fakeCategoryRepository{})
	body := `{"name":"` + strings.Repeat("x", MaxRequestBodyBytes) + `","slug":"x"}`

	rec := do(t, toMux(Middleware(mux)), http.MethodPost, "/api/v1/categories", body)
	assertJSONError(t, rec, http.StatusBadRequest)
}

func TestMiddlewareLogsRequest(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	mux := newMux(&fakeProductRepository{}, &fakeCategoryRepository{})
	do(t, toMux(Middleware(mux)), http.MethodGet, "/api/v1/products/not-a-uuid", "")

	line := buf.String()
	for _, want := range []string{`"msg":"http request"`, `"method":"GET"`, `"path":"/api/v1/products/not-a-uuid"`, `"status":400`} {
		if !strings.Contains(line, want) {
			t.Fatalf("log line %s does not contain %s", line, want)
		}
	}
}

// toMux adapts a handler to the do helper, which takes a *http.ServeMux.
func toMux(h http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/", h)
	return mux
}
