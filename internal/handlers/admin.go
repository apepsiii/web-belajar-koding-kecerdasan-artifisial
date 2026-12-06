package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"koding-learn/internal/models"
)

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// RequireAdmin memverifikasi token sesi admin pada cookie.
func (h *Handler) RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("admin_token")
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Login admin diperlukan"})
			return
		}
		var adminID int64
		var username string
		err = h.DB.QueryRow(`
			SELECT a.id, a.username
			FROM admin_sessions s
			JOIN admins a ON a.id = s.admin_id
			WHERE s.token = ? AND s.expires_at > CURRENT_TIMESTAMP
		`, token).Scan(&adminID, &username)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sesi admin tidak valid atau kedaluwarsa"})
			return
		}
		c.Set("admin_id", adminID)
		c.Set("admin_username", username)
		c.Next()
	}
}

// AdminLogin memverifikasi kredensial admin dan membuat sesi cookie.
func (h *Handler) AdminLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data login tidak valid"})
		return
	}

	var adminID int64
	var username, hash string
	err := h.DB.QueryRow(
		`SELECT id, username, password_hash FROM admins WHERE username = ?`,
		strings.TrimSpace(req.Username),
	).Scan(&adminID, &username, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah"})
		return
	}

	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat sesi"})
		return
	}
	expiresAt := time.Now().Add(24 * time.Hour).UTC().Format("2006-01-02 15:04:05")
	if _, err := h.DB.Exec(`INSERT INTO admin_sessions (token, admin_id, expires_at) VALUES (?, ?, ?)`, token, adminID, expiresAt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan sesi"})
		return
	}

	c.SetCookie("admin_token", token, 86400, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"username": username})
}

// AdminLogout menghapus sesi admin aktif.
func (h *Handler) AdminLogout(c *gin.Context) {
	if token, err := c.Cookie("admin_token"); err == nil && token != "" {
		_, _ = h.DB.Exec(`DELETE FROM admin_sessions WHERE token = ?`, token)
	}
	c.SetCookie("admin_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// AdminMe mengembalikan info admin yang sedang login.
func (h *Handler) AdminMe(c *gin.Context) {
	username, _ := c.Get("admin_username")
	c.JSON(http.StatusOK, gin.H{"username": username})
}

// AdminListQuestions mengembalikan seluruh bank soal beserta kunci jawaban untuk manajemen admin.
func (h *Handler) AdminListQuestions(c *gin.Context) {
	category := strings.TrimSpace(c.Query("category"))
	search := strings.TrimSpace(c.Query("q"))

	query := `SELECT id, category, difficulty, is_alternative, stimulus, question_text, option_a, option_b, option_c, option_d, option_e, correct_option, explanation, created_at FROM questions WHERE 1=1`
	args := make([]any, 0)
	if category != "" && category != "Semua" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	if search != "" {
		query += ` AND (LOWER(question_text) LIKE ? OR LOWER(stimulus) LIKE ?)`
		pat := "%" + strings.ToLower(search) + "%"
		args = append(args, pat, pat)
	}
	query += ` ORDER BY id DESC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat bank soal"})
		return
	}
	defer rows.Close()

	list := make([]models.Question, 0)
	for rows.Next() {
		var q models.Question
		var alt int
		if err := rows.Scan(
			&q.ID, &q.Category, &q.Difficulty, &alt, &q.Stimulus, &q.QuestionText,
			&q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD, &q.OptionE, &q.CorrectOption, &q.Explanation, &q.CreatedAt,
		); err == nil {
			q.IsAlternative = alt == 1
			list = append(list, q)
		}
	}
	c.JSON(http.StatusOK, gin.H{"questions": list})
}

func validateQuestionPayload(q *models.Question) string {
	q.Category = strings.TrimSpace(q.Category)
	q.Difficulty = strings.ToUpper(strings.TrimSpace(q.Difficulty))
	q.QuestionText = strings.TrimSpace(q.QuestionText)
	q.OptionA = strings.TrimSpace(q.OptionA)
	q.OptionB = strings.TrimSpace(q.OptionB)
	q.OptionC = strings.TrimSpace(q.OptionC)
	q.OptionD = strings.TrimSpace(q.OptionD)
	q.OptionE = strings.TrimSpace(q.OptionE)
	q.CorrectOption = strings.ToUpper(strings.TrimSpace(q.CorrectOption))

	if q.Category == "" || q.QuestionText == "" || q.OptionA == "" || q.OptionB == "" || q.OptionC == "" || q.OptionD == "" || q.OptionE == "" {
		return "Kategori, pertanyaan, dan opsi A–E wajib diisi"
	}
	if q.Difficulty != "LOTS" && q.Difficulty != "MOTS" && q.Difficulty != "HOTS" {
		q.Difficulty = "LOTS"
	}
	if q.CorrectOption != "A" && q.CorrectOption != "B" && q.CorrectOption != "C" && q.CorrectOption != "D" && q.CorrectOption != "E" {
		return "Kunci jawaban harus A, B, C, D, atau E"
	}
	return ""
}

// AdminCreateQuestion menambah soal baru ke SQLite.
func (h *Handler) AdminCreateQuestion(c *gin.Context) {
	var q models.Question
	if err := c.ShouldBindJSON(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}
	if msg := validateQuestionPayload(&q); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	alt := 0
	if q.IsAlternative {
		alt = 1
	}
	res, err := h.DB.Exec(`
		INSERT INTO questions (category, difficulty, is_alternative, stimulus, question_text, option_a, option_b, option_c, option_d, option_e, correct_option, explanation)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, q.Category, q.Difficulty, alt, q.Stimulus, q.QuestionText, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.OptionE, q.CorrectOption, strings.TrimSpace(q.Explanation))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambah soal"})
		return
	}
	q.ID, _ = res.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"question": q})
}

// AdminUpdateQuestion memperbarui data soal berdasarkan ID.
func (h *Handler) AdminUpdateQuestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID soal tidak valid"})
		return
	}
	var q models.Question
	if err := c.ShouldBindJSON(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}
	if msg := validateQuestionPayload(&q); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	alt := 0
	if q.IsAlternative {
		alt = 1
	}
	res, err := h.DB.Exec(`
		UPDATE questions
		SET category = ?, difficulty = ?, is_alternative = ?, stimulus = ?, question_text = ?,
		    option_a = ?, option_b = ?, option_c = ?, option_d = ?, option_e = ?, correct_option = ?, explanation = ?
		WHERE id = ?
	`, q.Category, q.Difficulty, alt, q.Stimulus, q.QuestionText, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.OptionE, q.CorrectOption, strings.TrimSpace(q.Explanation), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui soal"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Soal tidak ditemukan"})
		return
	}
	q.ID = id
	c.JSON(http.StatusOK, gin.H{"question": q})
}

// AdminDeleteQuestion menghapus soal berdasarkan ID.
func (h *Handler) AdminDeleteQuestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID soal tidak valid"})
		return
	}
	res, err := h.DB.Exec(`DELETE FROM questions WHERE id = ?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus soal"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Soal tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

// AdminListMaterials mengembalikan seluruh daftar materi ajar untuk admin.
func (h *Handler) AdminListMaterials(c *gin.Context) {
	rows, err := h.DB.Query(`SELECT id, slug, chapter_order, category, title, summary, content_html FROM materials ORDER BY chapter_order ASC, id ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat materi"})
		return
	}
	defer rows.Close()
	list := make([]models.Material, 0)
	for rows.Next() {
		var m models.Material
		if err := rows.Scan(&m.ID, &m.Slug, &m.ChapterOrder, &m.Category, &m.Title, &m.Summary, &m.ContentHTML); err == nil {
			list = append(list, m)
		}
	}
	c.JSON(http.StatusOK, gin.H{"materials": list})
}

// AdminCreateMaterial menambahkan materi ajar baru.
func (h *Handler) AdminCreateMaterial(c *gin.Context) {
	var m models.Material
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}
	m.Title = strings.TrimSpace(m.Title)
	m.Category = strings.TrimSpace(m.Category)
	if m.Title == "" || m.Category == "" || strings.TrimSpace(m.ContentHTML) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Judul, kategori, dan isi materi wajib diisi"})
		return
	}
	if strings.TrimSpace(m.Slug) == "" {
		m.Slug = strings.ToLower(strings.ReplaceAll(m.Title, " ", "-")) + "-" + strconv.FormatInt(time.Now().Unix(), 10)
	}
	res, err := h.DB.Exec(
		`INSERT INTO materials (slug, chapter_order, category, title, summary, content_html) VALUES (?, ?, ?, ?, ?, ?)`,
		m.Slug, m.ChapterOrder, m.Category, m.Title, m.Summary, m.ContentHTML,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambah materi"})
		return
	}
	m.ID, _ = res.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"material": m})
}

// AdminUpdateMaterial memperbarui materi ajar berdasarkan ID.
func (h *Handler) AdminUpdateMaterial(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID materi tidak valid"})
		return
	}
	var m models.Material
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}
	if strings.TrimSpace(m.Title) == "" || strings.TrimSpace(m.Category) == "" || strings.TrimSpace(m.ContentHTML) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Judul, kategori, dan isi materi wajib diisi"})
		return
	}
	_, err = h.DB.Exec(
		`UPDATE materials SET chapter_order = ?, category = ?, title = ?, summary = ?, content_html = ? WHERE id = ?`,
		m.ChapterOrder, strings.TrimSpace(m.Category), strings.TrimSpace(m.Title), strings.TrimSpace(m.Summary), m.ContentHTML, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui materi"})
		return
	}
	m.ID = id
	c.JSON(http.StatusOK, gin.H{"material": m})
}

// AdminDeleteMaterial menghapus materi ajar berdasarkan ID.
func (h *Handler) AdminDeleteMaterial(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID materi tidak valid"})
		return
	}
	if _, err := h.DB.Exec(`DELETE FROM materials WHERE id = ?`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus materi"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

// AdminStudentSummary menampilkan rekap progres belajar, latihan, dan riwayat nilai seluruh siswa.
func (h *Handler) AdminStudentSummary(c *gin.Context) {
	classFilter := strings.TrimSpace(c.Query("class_name"))
	query := `SELECT id, name, class_name, created_at FROM students WHERE 1=1`
	args := make([]any, 0)
	if classFilter != "" && classFilter != "Semua" {
		query += ` AND class_name = ?`
		args = append(args, classFilter)
	}
	query += ` ORDER BY class_name ASC, name ASC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data siswa"})
		return
	}

	studentsList := make([]models.Student, 0)
	for rows.Next() {
		var st models.Student
		if err := rows.Scan(&st.ID, &st.Name, &st.ClassName, &st.CreatedAt); err == nil {
			studentsList = append(studentsList, st)
		}
	}
	// Tutup cursor sebelum memanggil computeProgress agar tidak menahan koneksi DB saat query berikutnya berjalan.
	_ = rows.Close()

	summaries := make([]gin.H, 0, len(studentsList))
	for _, st := range studentsList {
		prog, _ := h.computeProgress(st.ID)
		summaries = append(summaries, gin.H{
			"student":  st,
			"progress": prog,
		})
	}

	// Riwayat nilai terbaru lintas siswa
	attQuery := `
		SELECT qa.id, qa.student_id, s.name, s.class_name, qa.mode, qa.category,
		       qa.total_questions, qa.correct_count, qa.score, qa.duration_seconds, qa.created_at
		FROM quiz_attempts qa
		JOIN students s ON s.id = qa.student_id
		WHERE 1=1
	`
	attArgs := make([]any, 0)
	if classFilter != "" && classFilter != "Semua" {
		attQuery += ` AND s.class_name = ?`
		attArgs = append(attArgs, classFilter)
	}
	attQuery += ` ORDER BY qa.id DESC LIMIT 100`

	attRows, err := h.DB.Query(attQuery, attArgs...)
	attempts := make([]models.QuizAttempt, 0)
	if err == nil {
		defer attRows.Close()
		for attRows.Next() {
			var a models.QuizAttempt
			if err := attRows.Scan(
				&a.ID, &a.StudentID, &a.StudentName, &a.ClassName, &a.Mode, &a.Category,
				&a.TotalQuestions, &a.CorrectCount, &a.Score, &a.DurationSeconds, &a.CreatedAt,
			); err == nil {
				attempts = append(attempts, a)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"students": summaries,
		"attempts": attempts,
	})
}
