package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/logger"
	"github.com/binary141/rest-template/middleware"
	"github.com/binary141/rest-template/roles"
	"github.com/binary141/rest-template/users"
	"github.com/gin-gonic/gin"
)

var frontendFS embed.FS

const (
	// shutdownTimeout is how long in-flight requests get to finish after a stop signal.
	shutdownTimeout = 10 * time.Second
	// readHeaderTimeout stops clients from holding connections open by sending headers slowly.
	readHeaderTimeout = 10 * time.Second
	defaultPort       = "8080"
)

func main() {
	if err := run(); err != nil {
		logger.Errorf("server stopped with error: %v", err)
		os.Exit(1)
	}
}

func run() error {
	// Stop on SIGINT or SIGTERM so in-flight requests can finish. Startup work uses this
	// context too, so a stop signal also cancels a migration in progress.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := db.Connect(); err != nil {
		return fmt.Errorf("db connect: %w", err)
	}
	defer func() {
		if err := db.DB.Close(); err != nil {
			logger.Warnf("close database: %v", err)
		}
	}()

	if err := db.RunMigrations(ctx); err != nil {
		return fmt.Errorf("db migrations: %w", err)
	}
	if err := db.UpsertRootUser(ctx); err != nil {
		logger.Warnf("upsert root user: %v", err)
	}
	if err := db.SeedAdminRole(ctx); err != nil {
		logger.Warnf("seed admin role: %v", err)
	}

	prod := os.Getenv("APP_ENV") == "production"
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	// Only trust X-Forwarded-For from proxies listed in TRUSTED_PROXIES
	// (comma-separated IPs or CIDRs). Otherwise clients could spoof their IP
	// and bypass the login rate limit.
	var trusted []string
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			trusted = append(trusted, p)
		}
	}
	if err := r.SetTrustedProxies(trusted); err != nil {
		return fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}

	r.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
		logger.Errorf("panic recovered: %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.AbortWithStatus(http.StatusInternalServerError)
	}))
	if !prod {
		r.Use(middleware.RequestLogger())
	}

	r.GET("/healthcheck", func(c *gin.Context) {
		c.String(http.StatusOK, "RUNNING")
	})

	api := r.Group("/api")
	api.Use(middleware.BodyLimit())
	api.POST("/login", users.Login)

	secured := api.Group("")
	secured.Use(middleware.SessionCheck)

	admin := middleware.RequireRole(db.AdminRole)

	secured.GET("/me", users.Me)
	secured.POST("/me/password", users.ChangePassword)

	secured.POST("/logout", users.Logout)
	secured.POST("/logout/all", users.LogoutAll)
	secured.POST("/users", admin, users.CreateUser)
	secured.PATCH("/users/:userId", middleware.RequireSelfOr(db.AdminRole), users.UpdateUser)
	secured.GET("/users/:userId/roles", middleware.RequireSelfOr(db.AdminRole), roles.GetUserRoles)
	secured.POST("/users/:userId/roles", admin, roles.AssignRole)
	secured.DELETE("/users/:userId/roles/:roleId", admin, roles.RemoveRole)

	secured.GET("/roles", admin, roles.GetRoles)
	secured.POST("/roles", admin, roles.CreateRole)
	secured.PATCH("/roles/:roleId", admin, roles.UpdateRole)
	secured.DELETE("/roles/:roleId", admin, roles.DeleteRole)

	if prod {
		if err := serveUI(r, frontendFS); err != nil {
			return fmt.Errorf("serve ui: %w", err)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	listenErr := make(chan error, 1)
	go func() {
		// This goroutine is outside the HTTP recovery middleware, so a panic must be caught here.
		defer func() {
			if rec := recover(); rec != nil {
				listenErr <- fmt.Errorf("listener panicked: %v", rec)
			}
		}()
		listenErr <- srv.ListenAndServe()
	}()
	logger.Infof("server listening on port %s", port)

	select {
	case err := <-listenErr:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}

	logger.Infof("shutting down (timeout %s)", shutdownTimeout)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Info("server stopped")
	return nil
}

func serveUI(r *gin.Engine, uiFS embed.FS) error {
	distFS, err := fs.Sub(uiFS, "dist")
	if err != nil {
		return err
	}

	assetsFS, err := fs.Sub(distFS, "assets")
	if err != nil {
		return err
	}

	r.StaticFS("/assets", http.FS(assetsFS))

	r.GET("/favicon.svg", func(c *gin.Context) {
		data, err := fs.ReadFile(distFS, "favicon.svg")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, "image/svg+xml", data)
	})

	r.NoRoute(func(c *gin.Context) {
		data, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "index.html not found")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
	return nil
}
