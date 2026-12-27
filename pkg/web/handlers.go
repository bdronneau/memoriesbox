package web

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bdronneau/memoriesbox/pkg/repositories"
	"github.com/bdronneau/memoriesbox/pkg/repositories/models"

	"github.com/labstack/echo/v5"
	"github.com/rs/xid"
)

const (
	maxQuoteLength  = 2000
	maxAuthorLength = 200
)

type page struct {
	Title  string
	Memory models.Memory
	Form   memoryForm
	Errors []string
	// Private is set on the pages behind the login.
	Private bool
	CanAdd  bool
}

type memoryForm struct {
	Quote  string
	Author string
	Date   string
}

func (a *App) readyHandler(c *echo.Context) error {
	if err := a.repositories.PingDB(c.Request().Context()); err != nil {
		slog.Error("Ping database", "error", err)

		return NewSimpleResponse(c, http.StatusServiceUnavailable, "DB is not available")
	}

	return NewSimpleResponse(c, http.StatusOK, "I'm ready")
}

func (a *App) liveHandler(c *echo.Context) error {
	return NewSimpleResponse(c, http.StatusOK, "I'm live good")
}

func (a *App) versionHandler(c *echo.Context) error {
	return c.String(http.StatusOK, a.version)
}

func (a *App) countMemories(c *echo.Context) error {
	count, err := a.repositories.CountMemories(c.Request().Context())
	if err != nil {
		return fmt.Errorf("count memories: %w", err)
	}

	return c.String(http.StatusOK, strconv.FormatInt(count, 10))
}

func (a *App) getMemory(c *echo.Context) error {
	previous := c.QueryParam("previous")
	if _, err := xid.FromString(previous); err != nil {
		previous = ""
	}

	memory, err := a.repositories.GetRandomMemory(c.Request().Context(), previous)
	if err != nil && !errors.Is(err, repositories.ErrNoMemory) {
		return fmt.Errorf("get a random memory: %w", err)
	}

	return c.Render(http.StatusOK, "index.html", page{Title: "Shuffle", Memory: memory, Private: true, CanAdd: a.featAddMemory})
}

func (a *App) addMemory(c *echo.Context) error {
	return a.renderForm(c, http.StatusOK, memoryForm{}, nil)
}

func (a *App) addAPIMemory(c *echo.Context) error {
	if err := parseForm(c); err != nil {
		return err
	}

	// PostFormValue ignores the query string, which the body limit does not cover.
	form := memoryForm{
		Quote:  strings.TrimSpace(c.Request().PostFormValue("quote")),
		Author: strings.TrimSpace(c.Request().PostFormValue("author")),
		Date:   strings.TrimSpace(c.Request().PostFormValue("date")),
	}

	date, validationErrors := form.validate()
	if len(validationErrors) > 0 {
		return a.renderForm(c, http.StatusBadRequest, form, validationErrors)
	}

	if err := a.repositories.AddMemory(c.Request().Context(), form.Quote, form.Author, date); err != nil {
		return fmt.Errorf("add a memory: %w", err)
	}

	return c.Redirect(http.StatusSeeOther, "/")
}

// parseForm reads the whole body, so that its errors are not mistaken for missing values.
func parseForm(c *echo.Context) error {
	_, err := c.FormValues()
	if err != nil && echo.StatusCode(err) == 0 {
		return echo.ErrBadRequest.Wrap(err)
	}

	return err
}

func (a *App) renderForm(c *echo.Context, status int, form memoryForm, validationErrors []string) error {
	return c.Render(status, "memory_add.html", page{Title: "Add", Form: form, Errors: validationErrors, Private: true, CanAdd: a.featAddMemory})
}

func validateText(name, value string, maxLength int) []string {
	switch {
	case value == "":
		return []string{"No " + name}
	case !utf8.ValidString(value) || strings.ContainsRune(value, 0):
		return []string{"Invalid characters in " + name}
	case utf8.RuneCountInString(value) > maxLength:
		return []string{fmt.Sprintf("The %s is longer than %d characters", name, maxLength)}
	default:
		return nil
	}
}

func (mf memoryForm) validate() (time.Time, []string) {
	var validationErrors []string

	validationErrors = append(validationErrors, validateText("quote", mf.Quote, maxQuoteLength)...)
	validationErrors = append(validationErrors, validateText("author", mf.Author, maxAuthorLength)...)

	if mf.Date == "" {
		return time.Time{}, append(validationErrors, "No date")
	}

	date, err := time.Parse(time.DateOnly, mf.Date)
	if err != nil {
		validationErrors = append(validationErrors, "Date invalid format")
	}

	return date, validationErrors
}
