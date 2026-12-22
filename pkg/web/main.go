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

	"github.com/bdronneau/memoriesbox/pkg/repositories"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	maxBodySize = 64 * 1024

	contentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src https://cdnjs.cloudflare.com; " +
		"font-src https://cdnjs.cloudflare.com; img-src 'self'; manifest-src 'self'; form-action 'self'; " +
		"base-uri 'none'; frame-ancestors 'none'"
)

// App of package
type App struct {
	repositories  repositories.App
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

func GetConfig(fs *flag.FlagSet) Config {
	return Config{
		address:       fs.String("api-address", "localhost", "API address"),
		debug:         fs.Bool("api-debug", false, "Expose internal errors in API responses"),
		port:          fs.Int("api-port", 1080, "API Port"),
		featAddMemory: fs.Bool("feat-add-memory", true, "Interface to add memory"),
		authPassword:  fs.String("auth-password", "", "Password shared by every user, 16 characters at least"),
	}
}

// New configures the routes, files holds the templates and static directories.
func New(config Config, files fs.FS, repoApp repositories.App) (*App, error) {
	auth, err := newAuthenticator(*config.authPassword)
	if err != nil {
		return nil, err
	}

	tpl, err := template.ParseFS(files, "templates/partials/*.html", "templates/*.html")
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
		version:       cmp.Or(os.Getenv("APP_VERSION"), "development"),
		featAddMemory: *config.featAddMemory,
	}

	e := echo.New()
	e.Logger = slog.Default()
	e.HTTPErrorHandler = errorHandler(*config.debug)
	e.Renderer = &echo.TemplateRenderer{Template: tpl}

	e.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		ContentSecurityPolicy: contentSecurityPolicy,
		ReferrerPolicy:        "same-origin",
	}))
	e.Use(middleware.Recover())
	e.Use(echo.WrapMiddleware(http.NewCrossOriginProtection().Handler))
	e.Use(middleware.BodyLimit(maxBodySize))

	e.GET("/probes/ready", app.readyHandler)
	e.GET("/probes/live", app.liveHandler)
	e.StaticFS("/static", static)
	e.GET("/login", app.loginPage)
	e.POST("/login", app.login)
	e.POST("/logout", app.logout)

	private := e.Group("", app.requireSession)
	private.GET("/version", app.versionHandler)
	private.GET("/api/memories/count", app.countMemories)
	private.GET("/", app.getMemory)

	if app.featAddMemory {
		private.POST("/api/memories/add", app.addAPIMemory)
		private.GET("/add", app.addMemory)
	}

	app.echo = e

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

// Handler returns the HTTP handler serving every route.
func (a *App) Handler() http.Handler {
	return a.echo
}

// Start serves until ctx is done, then waits for in-flight requests.
func (a *App) Start(ctx context.Context) error {
	return echo.StartConfig{Address: a.listenAddress, HideBanner: true}.Start(ctx, a.echo)
}
