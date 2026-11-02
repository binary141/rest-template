package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/logger"
	"github.com/binary141/rest-template/middleware"
	"github.com/binary141/rest-template/roles"
	"github.com/binary141/rest-template/users"
	"github.com/gin-gonic/gin"
)

var frontendFS embed.FS

func main() {
	if err := db.Connect(); err != nil {
		logger.Errorf("db connect: %v", err)
		os.Exit(1)
	}
	if err := db.RunMigrations(); err != nil {
		logger.Errorf("db migrations: %v", err)
		os.Exit(1)
	}
	if err := db.UpsertRootUser(); err != nil {
		logger.Warnf("upsert root user: %v", err)
	}
	if err := db.SeedAdminRole(); err != nil {
		logger.Warnf("seed admin role: %v", err)
	}

	prod := os.Getenv("APP_ENV") == "production"
	if prod {
		gin.SetMode(gin.ReleaseMode)
	}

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
		logger.Errorf("invalid TRUSTED_PROXIES: %v", err)
		return
	}

	r.Use(gin.Recovery())
	if !prod {
		r.Use(middleware.RequestLogger())
	}

	r.GET("/healthcheck", func(c *gin.Context) {
		c.String(http.StatusOK, "RUNNING")
	})

	r.POST("/login", users.Login)

	secured := r.Group("")
	secured.Use(middleware.SessionCheck)

	admin := middleware.RequireRole("admin")

	secured.POST("/logout", users.Logout)
	secured.POST("/users", admin, users.CreateUser)
	secured.PATCH("/users/:userId", middleware.RequireSelfOr("userId", "admin"), users.UpdateUser)
	secured.GET("/users/:userId/roles", middleware.RequireSelfOr("userId", "admin"), roles.GetUserRoles)
	secured.POST("/users/:userId/roles", admin, roles.AssignRole)
	secured.DELETE("/users/:userId/roles/:roleId", admin, roles.RemoveRole)

	secured.GET("/roles", admin, roles.GetRoles)
	secured.POST("/roles", admin, roles.CreateRole)
	secured.PATCH("/roles/:roleId", admin, roles.UpdateRole)
	secured.DELETE("/roles/:roleId", admin, roles.DeleteRole)

	if prod {
		serveUI(r, frontendFS)
	}

	if err := r.Run(":8080"); err != nil {
		logger.Errorf("failed to start server: %v", err)
	}
}

func serveUI(r *gin.Engine, uiFS embed.FS) {
	distFS, err := fs.Sub(uiFS, "dist")
	if err != nil {
		panic(err)
	}

	assetsFS, err := fs.Sub(distFS, "assets")
	if err != nil {
		panic(err)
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
}
