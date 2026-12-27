package web

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bdronneau/memoriesbox/pkg/mocks"
	"github.com/bdronneau/memoriesbox/pkg/repositories"
	"github.com/bdronneau/memoriesbox/pkg/repositories/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

var errDatabase = errors.New("password authentication failed for user secret")

const testPassword = "correct horse battery"

func newAnonymousApp(t *testing.T, featAddMemory bool) (*App, *mocks.Repositories) {
	t.Helper()

	address, debug, port, password := "localhost", false, 1080, testPassword
	repoApp := mocks.NewRepositories(gomock.NewController(t))

	webApp, err := New(Config{
		address:       &address,
		debug:         &debug,
		port:          &port,
		featAddMemory: &featAddMemory,
		authPassword:  &password,
	}, os.DirFS("../../cmd/webapp"), repoApp)
	require.NoError(t, err)

	return webApp, repoApp
}

// newTestApp adds a valid session to every request.
func newTestApp(t *testing.T, featAddMemory bool) (http.Handler, *mocks.Repositories) {
	t.Helper()

	webApp, repoApp := newAnonymousApp(t, featAddMemory)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.AddCookie(newSessionCookie(webApp.auth.newSession(time.Now().Add(time.Hour)), 0))
		webApp.Handler().ServeHTTP(w, r)
	}), repoApp
}

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

	return rec
}

func postMemory(t *testing.T, handler http.Handler, form url.Values, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/memories/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestGetMemory(t *testing.T) {
	t.Parallel()

	t.Run("memory", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().GetRandomMemory(gomock.Any(), "").Return(models.Memory{
			ID:      "9m4e2mr0ui3e8a215n4g",
			Author:  "John Doe",
			Content: "This is a <b>memory</b>",
			Append:  "2022-01-01",
		}, nil)

		rec := get(t, handler, "/")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "John Doe")
		assert.Contains(t, rec.Body.String(), "This is a &lt;b&gt;memory&lt;/b&gt;")
		assert.Contains(t, rec.Body.String(), "2022-01-01")
		assert.Contains(t, rec.Body.String(), `href="/?previous=9m4e2mr0ui3e8a215n4g"`)
	})

	t.Run("previous memory", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().GetRandomMemory(gomock.Any(), "9m4e2mr0ui3e8a215n4g").Return(models.Memory{}, repositories.ErrNoMemory)

		assert.Equal(t, http.StatusOK, get(t, handler, "/?previous=9m4e2mr0ui3e8a215n4g").Code)
	})

	t.Run("invalid previous memory is ignored", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().GetRandomMemory(gomock.Any(), "").Return(models.Memory{}, repositories.ErrNoMemory)

		assert.Equal(t, http.StatusOK, get(t, handler, "/?previous=%00").Code)
	})

	t.Run("empty box", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().GetRandomMemory(gomock.Any(), "").Return(models.Memory{}, repositories.ErrNoMemory)

		rec := get(t, handler, "/")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "No memory yet")
	})

	t.Run("database error is not exposed", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().GetRandomMemory(gomock.Any(), "").Return(models.Memory{}, errDatabase)

		rec := get(t, handler, "/")

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.NotContains(t, rec.Body.String(), "secret")
	})
}

func TestProbes(t *testing.T) {
	t.Parallel()

	handler, repoApp := newTestApp(t, true)

	rec := get(t, handler, "/probes/live")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "I'm live good")

	repoApp.EXPECT().PingDB(gomock.Any()).Return(nil)
	assert.Equal(t, http.StatusOK, get(t, handler, "/probes/ready").Code)

	repoApp.EXPECT().PingDB(gomock.Any()).Return(errDatabase)
	assert.Equal(t, http.StatusServiceUnavailable, get(t, handler, "/probes/ready").Code)
}

func TestCountMemories(t *testing.T) {
	t.Parallel()

	handler, repoApp := newTestApp(t, true)
	repoApp.EXPECT().CountMemories(gomock.Any()).Return(int64(2), nil)

	rec := get(t, handler, "/api/memories/count")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "2", rec.Body.String())
}

func TestVersion(t *testing.T) {
	t.Setenv("APP_VERSION", "")
	handler, _ := newTestApp(t, true)
	assert.Equal(t, "development", get(t, handler, "/version").Body.String())

	t.Setenv("APP_VERSION", "v1.2.3")
	handler, _ = newTestApp(t, true)
	assert.Equal(t, "v1.2.3", get(t, handler, "/version").Body.String())
}

func TestStatic(t *testing.T) {
	t.Parallel()

	handler, _ := newTestApp(t, true)

	assert.Equal(t, http.StatusOK, get(t, handler, "/static/favicon.ico").Code)
	assert.Equal(t, http.StatusNotFound, get(t, handler, "/static/missing.ico").Code)
}

func TestAddMemory(t *testing.T) {
	t.Parallel()

	valid := url.Values{"author": {" John "}, "date": {"2022-12-12"}, "quote": {"Hello"}}
	date := time.Date(2022, 12, 12, 0, 0, 0, 0, time.UTC)

	t.Run("created", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().AddMemory(gomock.Any(), "Hello", "John", date).Return(nil)

		rec := postMemory(t, handler, valid, map[string]string{"Sec-Fetch-Site": "same-origin"})

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Equal(t, "/", rec.Header().Get("Location"))
	})

	t.Run("database error is not exposed", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().AddMemory(gomock.Any(), "Hello", "John", date).Return(errDatabase)

		rec := postMemory(t, handler, valid, nil)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.NotContains(t, rec.Body.String(), "secret")
	})

	t.Run("cross-origin", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestApp(t, true)

		assert.Equal(t, http.StatusForbidden, postMemory(t, handler, valid, map[string]string{"Sec-Fetch-Site": "cross-site"}).Code)
		assert.Equal(t, http.StatusForbidden, postMemory(t, handler, valid, map[string]string{"Origin": "https://evil.example"}).Code)
	})

	t.Run("too large", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestApp(t, true)

		rec := postMemory(t, handler, url.Values{"quote": {strings.Repeat("a", maxBodySize)}}, nil)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})

	t.Run("too large without content length", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestApp(t, true)

		body := url.Values{"quote": {strings.Repeat("a", maxBodySize)}}.Encode()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/memories/add?"+valid.Encode(), io.MultiReader(strings.NewReader(body)))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})

	t.Run("query string is ignored", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestApp(t, true)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/memories/add?"+valid.Encode(), nil)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("multipart", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, true)
		repoApp.EXPECT().AddMemory(gomock.Any(), "Hello", "John", date).Return(nil)

		var body bytes.Buffer

		writer := multipart.NewWriter(&body)
		for name := range valid {
			require.NoError(t, writer.WriteField(name, valid.Get(name)))
		}

		require.NoError(t, writer.Close())
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/memories/add", &body)
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusSeeOther, rec.Code)
	})

	t.Run("malformed body", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestApp(t, true)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/memories/add", strings.NewReader("quote=%zz"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("disabled", func(t *testing.T) {
		t.Parallel()

		handler, repoApp := newTestApp(t, false)
		repoApp.EXPECT().GetRandomMemory(gomock.Any(), "").Return(models.Memory{}, repositories.ErrNoMemory)

		assert.Equal(t, http.StatusNotFound, get(t, handler, "/add").Code)
		assert.Equal(t, http.StatusNotFound, postMemory(t, handler, valid, nil).Code)
		assert.NotContains(t, get(t, handler, "/").Body.String(), `href="/add"`)
	})
}

func TestAddMemoryValidation(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		form     url.Values
		expected []string
		absent   []string
	}{
		"empty": {
			form:     url.Values{},
			expected: []string{"No quote", "No author", "No date"},
			absent:   []string{"Date invalid format"},
		},
		"blank author keeps the other fields": {
			form:     url.Values{"author": {"  "}, "date": {"2022-12-12"}, "quote": {"Keep me"}},
			expected: []string{"No author", ">Keep me</textarea>", `value="2022-12-12"`},
			absent:   []string{"No quote", "No date"},
		},
		"invalid date": {
			form:     url.Values{"author": {"John"}, "date": {"12/12/2022"}, "quote": {"Hello"}},
			expected: []string{"Date invalid format"},
			absent:   []string{"No date"},
		},
		"NUL and invalid UTF-8": {
			form:     url.Values{"author": {"Jo\x00hn"}, "date": {"2022-12-12"}, "quote": {"\xff"}},
			expected: []string{"Invalid characters in author", "Invalid characters in quote"},
		},
		"too long": {
			form:     url.Values{"author": {strings.Repeat("é", maxAuthorLength+1)}, "date": {"2022-12-12"}, "quote": {strings.Repeat("é", maxQuoteLength)}},
			expected: []string{"The author is longer than 200 characters"},
			absent:   []string{"The quote is longer"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			handler, _ := newTestApp(t, true)

			rec := postMemory(t, handler, testCase.form, nil)

			assert.Equal(t, http.StatusBadRequest, rec.Code)

			for _, expected := range testCase.expected {
				assert.Contains(t, rec.Body.String(), expected)
			}

			for _, absent := range testCase.absent {
				assert.NotContains(t, rec.Body.String(), absent)
			}
		})
	}
}
