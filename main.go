package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"koding-learn/internal/db"
	"koding-learn/internal/handlers"
	"koding-learn/internal/seed"
)

//go:embed templates/*.html static/*
var embeddedFS embed.FS

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/koding.db"
	}

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("gagal membuka database: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if err := seed.Run(conn); err != nil {
		log.Fatalf("gagal mengisi data awal: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := gin.Default()
	h := &handlers.Handler{DB: conn}

	staticSub, err := fs.Sub(embeddedFS, "static")
	if err != nil {
		log.Fatalf("gagal memuat static fs: %v", err)
	}
	r.StaticFS("/static", http.FS(staticSub))

	serveHTML := func(name string) gin.HandlerFunc {
		return func(c *gin.Context) {
			data, err := embeddedFS.ReadFile("templates/" + name)
			if err != nil {
				c.String(http.StatusInternalServerError, "Template tidak ditemukan")
				return
			}
			c.Data(http.StatusOK, "text/html; charset=utf-8", data)
		}
	}

	r.GET("/", serveHTML("index.html"))
	r.GET("/kisi-kisi", serveHTML("kisikisi.html"))
	r.GET("/admin", serveHTML("admin.html"))
	r.GET("/admin/login", serveHTML("admin.html"))

	api := r.Group("/api")
	{
		// Endpoint Publik Kisi-Kisi & Siswa
		api.GET("/kisi-kisi", h.GetKisiKisi)
		api.POST("/student/enter", h.StudentEnter)
		api.POST("/student/logout", h.StudentLogout)
		api.GET("/student/me", h.StudentDashboard)
		api.POST("/materials/:id/toggle", h.ToggleMaterialProgress)
		api.GET("/quiz/start", h.StartQuiz)
		api.POST("/quiz/submit", h.SubmitQuiz)
		api.GET("/attempts/:id", h.GetAttemptDetail)

		// Endpoint Auth Admin
		api.POST("/admin/login", h.AdminLogin)
		api.POST("/admin/logout", h.AdminLogout)

		// Endpoint Terproteksi Admin
		adm := api.Group("/admin")
		adm.Use(h.RequireAdmin())
		{
			adm.GET("/me", h.AdminMe)
			adm.GET("/questions", h.AdminListQuestions)
			adm.POST("/questions", h.AdminCreateQuestion)
			adm.PUT("/questions/:id", h.AdminUpdateQuestion)
			adm.DELETE("/questions/:id", h.AdminDeleteQuestion)
			adm.GET("/materials", h.AdminListMaterials)
			adm.POST("/materials", h.AdminCreateMaterial)
			adm.PUT("/materials/:id", h.AdminUpdateMaterial)
			adm.DELETE("/materials/:id", h.AdminDeleteMaterial)
			adm.GET("/students", h.AdminStudentSummary)
		}
	}

	log.Printf("Koding & AI Lab berjalan di http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
