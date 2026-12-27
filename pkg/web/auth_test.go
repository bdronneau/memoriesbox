package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bdronneau/memoriesbox/pkg/repositories"
	"github.com/bdronneau/memoriesbox/pkg/repositories/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func send(t *testing.T, handler http.Handler, method, path, body string, headers map[string]string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestLogin(t *testing.T) {
	t.Parallel()

	webApp, repoApp := newAnonymousApp(t, true)
	handler := webApp.Handler()

	rec := send(t, handler, http.MethodPost, "/login", url.Values{"password": {testPassword}}.Encode(), nil)

	assert.Equal(t, http.StatusSeeOther, rec.Code)
	assert.Equal(t, "/", rec.Header().Get("Location"))
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, "__Host-memoriesbox", cookies[0].Name)
	assert.Equal(t, "/", cookies[0].Path)
	assert.Empty(t, cookies[0].Domain)
	assert.Equal(t, 30*24*60*60, cookies[0].MaxAge)
	assert.True(t, cookies[0].Secure)
	assert.True(t, cookies[0].HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)

	repoApp.EXPECT().GetRandomMemory(gomock.Any(), "").Return(models.Memory{}, repositories.ErrNoMemory)

	rec = send(t, handler, http.MethodGet, "/", "", nil, cookies[0])
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))

	rec = send(t, handler, http.MethodPost, "/logout", "", nil, cookies[0])
	assert.Equal(t, "/login", rec.Header().Get("Location"))
	cookies = rec.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, "__Host-memoriesbox", cookies[0].Name)
	assert.Negative(t, cookies[0].MaxAge)
	// Browsers ignore a __Host- cookie without these attributes, the session would survive the logout.
	assert.Equal(t, "/", cookies[0].Path)
	assert.True(t, cookies[0].Secure)
}

func TestLoginRefused(t *testing.T) {
	t.Parallel()

	webApp, _ := newAnonymousApp(t, true)
	valid := url.Values{"password": {testPassword}}.Encode()

	testCases := map[string]struct {
		path    string
		body    string
		headers map[string]string
		status  int
	}{
		"wrong":           {path: "/login", body: "password=nope", status: http.StatusUnauthorized},
		"empty":           {path: "/login", status: http.StatusUnauthorized},
		"in query string": {path: "/login?" + valid, status: http.StatusUnauthorized},
		"cross-origin":    {path: "/login", body: valid, headers: map[string]string{"Sec-Fetch-Site": "cross-site"}, status: http.StatusForbidden},
		"too large":       {path: "/login", body: valid + "&a=" + strings.Repeat("a", maxBodySize), status: http.StatusRequestEntityTooLarge},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rec := send(t, webApp.Handler(), http.MethodPost, testCase.path, testCase.body, testCase.headers)

			assert.Equal(t, testCase.status, rec.Code)
			assert.Empty(t, rec.Result().Cookies())
		})
	}
}

func TestPrivateRoutes(t *testing.T) {
	t.Parallel()

	webApp, _ := newAnonymousApp(t, true)
	other, err := newAuthenticator("another long password")
	require.NoError(t, err)

	later := time.Now().Add(time.Hour)
	valid := webApp.auth.newSession(later)
	_, signature, _ := strings.Cut(valid, ".")

	sessions := map[string]string{
		"none":             "",
		"garbage":          "garbage",
		"expired":          webApp.auth.newSession(time.Now().Add(-time.Second)),
		"other password":   other.newSession(later),
		"extended expiry":  "99999999999." + signature,
		"no signature":     "99999999999.",
		"signature suffix": valid + "AAAA",
	}
	routes := []struct{ method, path string }{
		{http.MethodGet, "/"},
		{http.MethodGet, "/add"},
		{http.MethodPost, "/api/memories/add"},
		{http.MethodGet, "/api/memories/count"},
		{http.MethodGet, "/version"},
	}

	// The mock has no expectation: reaching the database fails the test.
	for name, session := range sessions {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, route := range routes {
				body := "author=John&date=2022-12-12&quote=Hello"

				rec := send(t, webApp.Handler(), route.method, route.path, body, nil, newSessionCookie(session, 0))
				assert.Equal(t, http.StatusUnauthorized, rec.Code, route.path)

				rec = send(t, webApp.Handler(), route.method, route.path, body, map[string]string{"Accept": "text/html,*/*"}, newSessionCookie(session, 0))
				assert.Equal(t, http.StatusSeeOther, rec.Code, route.path)
				assert.Equal(t, "/login", rec.Header().Get("Location"), route.path)
			}
		})
	}
}

func TestPublicRoutes(t *testing.T) {
	t.Parallel()

	webApp, repoApp := newAnonymousApp(t, true)
	repoApp.EXPECT().PingDB(gomock.Any()).Return(nil)

	for _, path := range []string{"/login", "/static/style.css", "/probes/live", "/probes/ready"} {
		assert.Equal(t, http.StatusOK, send(t, webApp.Handler(), http.MethodGet, path, "", nil).Code, path)
	}

	assert.Equal(t, http.StatusUnauthorized, send(t, webApp.Handler(), http.MethodGet, "/missing", "", nil).Code)

	rec := send(t, webApp.Handler(), http.MethodGet, "/login", "", nil)
	assert.NotContains(t, rec.Body.String(), "/logout")
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "default-src 'none'; style-src 'self';")

	assert.Empty(t, send(t, webApp.Handler(), http.MethodGet, "/logout", "", nil).Result().Cookies())
}

func TestShortPasswordIsRefused(t *testing.T) {
	t.Parallel()

	_, err := newAuthenticator("sixteen letters!")
	require.NoError(t, err)

	address, debug, port, featAddMemory := "localhost", false, 1080, true

	for _, password := range []string{"", "fifteen letters"} {
		_, err := New(Config{address: &address, debug: &debug, port: &port, featAddMemory: &featAddMemory, authPassword: &password}, os.DirFS("../../cmd/webapp"), nil)
		assert.Error(t, err)
	}
}
