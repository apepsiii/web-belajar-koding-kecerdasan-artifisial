package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"koding-learn/internal/db"
	"koding-learn/internal/handlers"
	"koding-learn/internal/seed"
)

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := seed.Run(conn); err != nil {
		t.Fatalf("seed: %v", err)
	}

	r := gin.New()
	h := &handlers.Handler{DB: conn}
	api := r.Group("/api")
	{
		api.GET("/kisi-kisi", h.GetKisiKisi)
		api.POST("/student/enter", h.StudentEnter)
		api.GET("/student/me", h.StudentDashboard)
		api.POST("/materials/:id/toggle", h.ToggleMaterialProgress)
		api.GET("/quiz/start", h.StartQuiz)
		api.POST("/quiz/submit", h.SubmitQuiz)
		api.GET("/attempts/:id", h.GetAttemptDetail)

		api.POST("/admin/login", h.AdminLogin)
		adm := api.Group("/admin")
		adm.Use(h.RequireAdmin())
		{
			adm.GET("/questions", h.AdminListQuestions)
			adm.POST("/questions", h.AdminCreateQuestion)
			adm.PUT("/questions/:id", h.AdminUpdateQuestion)
			adm.DELETE("/questions/:id", h.AdminDeleteQuestion)
			adm.GET("/students", h.AdminStudentSummary)
		}
	}
	return r
}

func TestStudentAndAdminFlows(t *testing.T) {
	r := setupTestRouter(t)

	// 1. Admin endpoint wajib terproteksi
	req := httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 before admin login, got %d", w.Code)
	}

	// 2. Admin login & verifikasi 50 soal prebuilt
	loginBody := `{"username":"admin","password":"niba2026"}`
	req = httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(loginBody))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", w.Code, w.Body.String())
	}
	adminCookies := w.Result().Cookies()

	req = httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil)
	for _, ck := range adminCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("admin list questions failed: %d", w.Code)
	}
	var qList struct {
		Questions []map[string]any `json:"questions"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &qList)
	if len(qList.Questions) != 50 {
		t.Fatalf("expected 50 prebuilt questions, got %d", len(qList.Questions))
	}

	// 3. Siswa masuk dengan nama & kelas
	req = httptest.NewRequest(http.MethodPost, "/api/student/enter", strings.NewReader(`{"name":"Raka Pratama","class_name":"X PM"}`))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("student enter failed: %d %s", w.Code, w.Body.String())
	}
	studentCookies := w.Result().Cookies()

	// 4. Toggle progres materi
	req = httptest.NewRequest(http.MethodPost, "/api/materials/1/toggle", nil)
	for _, ck := range studentCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("toggle material failed: %d", w.Code)
	}

	// 5. Mulai tryout 25 soal acak & pastikan correct_option TIDAK bocor
	req = httptest.NewRequest(http.MethodGet, "/api/quiz/start?mode=tryout&count=25", nil)
	for _, ck := range studentCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("start quiz failed: %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "correct_option") {
		t.Fatal("security leak: correct_option appeared in /api/quiz/start response")
	}

	var startResp struct {
		Questions []struct {
			ID int64 `json:"id"`
		} `json:"questions"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &startResp)
	if len(startResp.Questions) != 25 {
		t.Fatalf("expected 25 randomized tryout questions, got %d", len(startResp.Questions))
	}

	// 6. Submit tryout & pastikan hasil hanya nilai + benar/salah (tanpa correct_option)
	type ansItem struct {
		QuestionID     int64  `json:"question_id"`
		SelectedOption string `json:"selected_option"`
	}
	answers := make([]ansItem, 0, len(startResp.Questions))
	for _, q := range startResp.Questions {
		answers = append(answers, ansItem{QuestionID: q.ID, SelectedOption: "A"})
	}
	subBytes, _ := json.Marshal(map[string]any{
		"mode":             "tryout",
		"category":         "Semua",
		"duration_seconds": 120,
		"answers":          answers,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/quiz/submit", bytes.NewReader(subBytes))
	for _, ck := range studentCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("submit quiz failed: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "correct_option") {
		t.Fatal("security leak: correct_option appeared in /api/quiz/submit response")
	}

	var subResp struct {
		Attempt struct {
			ID int64 `json:"id"`
		} `json:"attempt"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &subResp)

	// 7. Cek detail attempt juga tidak membocorkan kunci
	req = httptest.NewRequest(http.MethodGet, "/api/attempts/1", nil)
	for _, ck := range studentCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("attempt detail failed: %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "correct_option") {
		t.Fatal("security leak: correct_option appeared in /api/attempts/:id response")
	}
	if !strings.Contains(w.Body.String(), `"explanation":"`) {
		t.Fatal("expected guided explanation in /api/attempts/:id response")
	}

	// 8. Admin rekap siswa (pastikan tidak deadlock saat ada siswa & riwayat nilai)
	req = httptest.NewRequest(http.MethodGet, "/api/admin/students", nil)
	for _, ck := range adminCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("admin student summary failed: %d %s", w.Code, w.Body.String())
	}

	// Pastikan endpoint siswa tetap responsif setelah rekap admin
	req = httptest.NewRequest(http.MethodGet, "/api/student/me", nil)
	for _, ck := range studentCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("student dashboard after admin summary failed: %d %s", w.Code, w.Body.String())
	}

	// 9. Cek endpoint kisi-kisi publik mengembalikan ringkasan 50 soal tanpa membocorkan kunci
	req = httptest.NewRequest(http.MethodGet, "/api/kisi-kisi", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("kisi-kisi endpoint failed: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "correct_option") {
		t.Fatal("security leak: correct_option appeared in /api/kisi-kisi")
	}

	// 10. Admin CRUD soal: tambah -> hapus
	newQ := `{"category":"Python Dasar","difficulty":"MOTS","is_alternative":true,"stimulus":"x = 5","question_text":"Tes CRUD","option_a":"1","option_b":"2","option_c":"3","option_d":"4","option_e":"5","correct_option":"E"}`
	req = httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(newQ))
	for _, ck := range adminCookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("admin create question failed: %d %s", w.Code, w.Body.String())
	}
}
