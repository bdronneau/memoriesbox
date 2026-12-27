package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSimpleResponse(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	require.NoError(t, NewSimpleResponse(echo.New().NewContext(req, rec), http.StatusOK, "test message"))

	assert.JSONEq(t, `{"message":"test message","code":200}`, rec.Body.String())
}
