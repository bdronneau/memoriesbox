package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	sessionCookie     = "__Host-memoriesbox"
	sessionLifetime   = 30 * 24 * time.Hour
	minPasswordLength = 16
)

// authenticator checks the shared password and signs sessions with a key derived from it: changing the password ends
// every session.
type authenticator struct {
	passwordHash [sha256.Size]byte
	key          []byte
}

func newAuthenticator(password string) (authenticator, error) {
	// Neither the login nor the session signature slows guessing down, the password has to be long.
	if len(password) < minPasswordLength {
		return authenticator{}, fmt.Errorf("auth-password must have at least %d characters", minPasswordLength)
	}

	return authenticator{
		passwordHash: sha256.Sum256([]byte(password)),
		key:          sign([]byte(password), "memoriesbox session key"),
	}, nil
}

func (a authenticator) checkPassword(password string) bool {
	hash := sha256.Sum256([]byte(password))

	return subtle.ConstantTimeCompare(hash[:], a.passwordHash[:]) == 1
}

// newSession returns "<expiry>.<signature>", expiry in Unix seconds.
func (a authenticator) newSession(expiry time.Time) string {
	payload := strconv.FormatInt(expiry.Unix(), 10)

	return payload + "." + base64.RawURLEncoding.EncodeToString(sign(a.key, payload))
}

func (a authenticator) checkSession(session string, now time.Time) bool {
	payload, encoded, _ := strings.Cut(session, ".")

	signature, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || !hmac.Equal(signature, sign(a.key, payload)) {
		return false
	}

	expiry, err := strconv.ParseInt(payload, 10, 64)

	return err == nil && now.Unix() < expiry
}

func sign(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))

	return mac.Sum(nil)
}

func (a *App) authenticated(c *echo.Context) bool {
	cookie, err := c.Cookie(sessionCookie)

	return err == nil && a.auth.checkSession(cookie.Value, time.Now())
}

// requireSession sends browsers without a valid session to the login page and answers 401 to other clients.
func (a *App) requireSession(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")

		if a.authenticated(c) {
			return next(c)
		}

		if strings.Contains(c.Request().Header.Get("Accept"), "text/html") {
			return c.Redirect(http.StatusSeeOther, "/login")
		}

		return echo.ErrUnauthorized
	}
}

func (a *App) loginPage(c *echo.Context) error {
	if a.authenticated(c) {
		return c.Redirect(http.StatusSeeOther, "/")
	}

	return renderLogin(c, http.StatusOK, nil)
}

func (a *App) login(c *echo.Context) error {
	if err := parseForm(c); err != nil {
		return err
	}

	if !a.auth.checkPassword(c.Request().PostFormValue("password")) {
		slog.Warn("Login failed")

		return renderLogin(c, http.StatusUnauthorized, []string{"Wrong password"})
	}

	c.SetCookie(newSessionCookie(a.auth.newSession(time.Now().Add(sessionLifetime)), int(sessionLifetime.Seconds())))

	return c.Redirect(http.StatusSeeOther, "/")
}

func (a *App) logout(c *echo.Context) error {
	c.SetCookie(newSessionCookie("", -1))

	return c.Redirect(http.StatusSeeOther, "/login")
}

func newSessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func renderLogin(c *echo.Context, status int, loginErrors []string) error {
	c.Response().Header().Set("Cache-Control", "no-store")

	return c.Render(status, "login.html", page{Title: "Login", Errors: loginErrors})
}
