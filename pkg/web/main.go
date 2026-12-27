package web

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	maxBodySize = 64 * 1024

	contentSecurityPolicy = "default-src 'none'; style-src 'self'; img-src 'self'; manifest-src 'self'; " +
		"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
)

type App struct {
	repositories  repository
	auth          authenticator
	echo          *echo.Echo
	listenAddress string
	version       string
	featAddMemory bool
}

type Config struct {
	address       *string
	debug         *bool
	port          *int
	featAddMemory *bool
	authPassword  *string
}

func GetConfig(flagSet *flag.FlagSet) Config {
	return Config{
		address:       flagSet.String("api-address", "localhost", "API address"),
		debug:         flagSet.Bool("api-debug", false, "Expose internal errors in API responses"),
		port:          flagSet.Int("api-port", 1080, "API Port"),
		featAddMemory: flagSet.Bool("feat-add-memory", true, "Interface to add memory"),
		authPassword:  flagSet.String("auth-password", "", "Password shared by every user, 16 characters at least"),
	}
}

func New(config Config, files fs.FS, repoApp repository) (*App, error) {
	auth, err := newAuthenticator(*config.authPassword)
	if err != nil {
		return nil, err
	}

	version := cmp.Or(os.Getenv("APP_VERSION"), "development")

	tpl, err := template.New("").Funcs(template.FuncMap{
		"version": func() string { return version },
	}).ParseFS(files, "templates/partials/*.html", "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	static, err := fs.Sub(files, "static")
	if err != nil {
		return nil, fmt.Errorf("open static files: %w", err)
	}

	app := &App{
		repositories:  repoApp,
		auth:          auth,
		listenAddress: net.JoinHostPort(*config.address, strconv.Itoa(*config.port)),
		version:       version,
		featAddMemory: *config.featAddMemory,
	}

	router := echo.New()
	router.Logger = slog.Default()
	router.HTTPErrorHandler = errorHandler(*config.debug)
	router.Renderer = &echo.TemplateRenderer{Template: tpl}

	router.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		ContentSecurityPolicy: contentSecurityPolicy,
		ReferrerPolicy:        "same-origin",
	}))
	router.Use(middleware.Recover())
	router.Use(echo.WrapMiddleware(http.NewCrossOriginProtection().Handler))
	router.Use(middleware.BodyLimit(maxBodySize))

	router.GET("/probes/ready", app.readyHandler)
	router.GET("/probes/live", app.liveHandler)
	router.StaticFS("/static", static)
	router.GET("/login", app.loginPage)
	router.POST("/login", app.login)
	router.POST("/logout", app.logout)

	private := router.Group("", app.requireSession)
	private.GET("/version", app.versionHandler)
	private.GET("/api/memories/count", app.countMemories)
	private.GET("/", app.getMemory)

	if app.featAddMemory {
		private.POST("/api/memories/add", app.addAPIMemory)
		private.GET("/add", app.addMemory)
	}

	app.echo = router

	return app, nil
}

// errorHandler logs server errors before answering, their details never reach the client unless expose is set.
func errorHandler(expose bool) echo.HTTPErrorHandler {
	respond := echo.DefaultHTTPErrorHandler(expose)

	return func(c *echo.Context, err error) {
		if _, status := echo.ResolveResponseStatus(c.Response(), err); status >= http.StatusInternalServerError {
			slog.Error("Request failed", "method", c.Request().Method, "path", c.Request().URL.Path, "error", err)
		}

		respond(c, err)
	}
}

func (a *App) Handler() http.Handler {
	return a.echo
}

// Start serves until ctx is done, then waits for in-flight requests.
func (a *App) Start(ctx context.Context) error {
	return echo.StartConfig{Address: a.listenAddress, HideBanner: true}.Start(ctx, a.echo)
}
