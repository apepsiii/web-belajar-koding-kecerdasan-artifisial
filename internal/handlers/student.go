package handlers

import (
	"database/sql"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"koding-learn/internal/models"
)

// Handler menampung dependensi database untuk endpoint publik siswa dan admin.
type Handler struct {
	DB *sql.DB
}

var allowedClasses = map[string]bool{
	"X PM":     true,
	"X MPLB":   true,
	"XI PM":    true,
	"XI MPLB":  true,
	"XII PM":   true,
	"XII MPLB": true,
}

func (h *Handler) currentStudentID(c *gin.Context) (int64, bool) {
	raw, err := c.Cookie("student_id")
	if err != nil || raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	var exists int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM students WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		return 0, false
	}
	return id, true
}

// StudentEnter mendaftarkan atau memulihkan sesi siswa berdasarkan nama dan kelas.
func (h *Handler) StudentEnter(c *gin.Context) {
	var req struct {
		Name      string `json:"name"`
		ClassName string `json:"class_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
		return
	}

	name := strings.Join(strings.Fields(strings.TrimSpace(req.Name)), " ")
	className := strings.TrimSpace(req.ClassName)
	if len(name) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama lengkap minimal 2 karakter"})
		return
	}
	if !allowedClasses[className] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pilihan kelas tidak valid"})
		return
	}

	nameLower := strings.ToLower(name)
	var st models.Student
	err := h.DB.QueryRow(
		`SELECT id, name, class_name, created_at FROM students WHERE name_lower = ? AND class_name = ?`,
		nameLower, className,
	).Scan(&st.ID, &st.Name, &st.ClassName, &st.CreatedAt)

	if err == sql.ErrNoRows {
		res, insErr := h.DB.Exec(
			`INSERT INTO students (name, name_lower, class_name) VALUES (?, ?, ?)`,
			name, nameLower, className,
		)
		if insErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data siswa"})
			return
		}
		id, _ := res.LastInsertId()
		_ = h.DB.QueryRow(
			`SELECT id, name, class_name, created_at FROM students WHERE id = ?`, id,
		).Scan(&st.ID, &st.Name, &st.ClassName, &st.CreatedAt)
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data siswa"})
		return
	}

	c.SetCookie("student_id", strconv.FormatInt(st.ID, 10), 86400*30, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"student": st})
}

// StudentLogout menghapus sesi siswa aktif.
func (h *Handler) StudentLogout(c *gin.Context) {
	c.SetCookie("student_id", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) computeProgress(studentID int64) (models.StudentProgress, error) {
	var p models.StudentProgress
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM materials`).Scan(&p.TotalMaterials)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM material_progress WHERE student_id = ?`, studentID).Scan(&p.CompletedMaterials)
	if p.TotalMaterials > 0 {
		p.MaterialPercent = math.Round((float64(p.CompletedMaterials)/float64(p.TotalMaterials))*1000) / 10
	}

	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM questions`).Scan(&p.TotalQuestionsBank)
	_ = h.DB.QueryRow(`
		SELECT COUNT(DISTINCT qa.question_id)
		FROM quiz_answers qa
		JOIN quiz_attempts qat ON qat.id = qa.attempt_id
		WHERE qat.student_id = ?
	`, studentID).Scan(&p.PracticedUniqueCount)
	if p.TotalQuestionsBank > 0 {
		p.PracticePercent = math.Round((float64(p.PracticedUniqueCount)/float64(p.TotalQuestionsBank))*1000) / 10
	}

	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM quiz_attempts WHERE student_id = ?`, studentID).Scan(&p.TotalAttempts)
	_ = h.DB.QueryRow(`SELECT COALESCE(MAX(score), 0) FROM quiz_attempts WHERE student_id = ? AND mode = 'tryout'`, studentID).Scan(&p.BestTryoutScore)
	_ = h.DB.QueryRow(`SELECT COALESCE(score, 0) FROM quiz_attempts WHERE student_id = ? ORDER BY id DESC LIMIT 1`, studentID).Scan(&p.LastScore)
	return p, nil
}

// StudentDashboard mengembalikan profil siswa, progres belajar, daftar materi, dan riwayat nilai.
func (h *Handler) StudentDashboard(c *gin.Context) {
	studentID, ok := h.currentStudentID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Silakan masukkan nama dan kelas terlebih dahulu"})
		return
	}

	var st models.Student
	if err := h.DB.QueryRow(
		`SELECT id, name, class_name, created_at FROM students WHERE id = ?`, studentID,
	).Scan(&st.ID, &st.Name, &st.ClassName, &st.CreatedAt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat profil siswa"})
		return
	}

	progress, _ := h.computeProgress(studentID)

	rows, err := h.DB.Query(`
		SELECT m.id, m.slug, m.chapter_order, m.category, m.title, m.summary, m.content_html,
		       CASE WHEN mp.id IS NOT NULL THEN 1 ELSE 0 END AS completed
		FROM materials m
		LEFT JOIN material_progress mp ON mp.material_id = m.id AND mp.student_id = ?
		ORDER BY m.chapter_order ASC, m.id ASC
	`, studentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat materi ajar"})
		return
	}
	defer rows.Close()

	materials := make([]models.Material, 0)
	for rows.Next() {
		var m models.Material
		var comp int
		if err := rows.Scan(&m.ID, &m.Slug, &m.ChapterOrder, &m.Category, &m.Title, &m.Summary, &m.ContentHTML, &comp); err == nil {
			m.Completed = comp == 1
			materials = append(materials, m)
		}
	}
	_ = rows.Close()

	attRows, err := h.DB.Query(`
		SELECT id, student_id, mode, category, total_questions, correct_count, score, duration_seconds, created_at
		FROM quiz_attempts
		WHERE student_id = ?
		ORDER BY id DESC
		LIMIT 50
	`, studentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat riwayat nilai"})
		return
	}

	attempts := make([]models.QuizAttempt, 0)
	for attRows.Next() {
		var a models.QuizAttempt
		if err := attRows.Scan(&a.ID, &a.StudentID, &a.Mode, &a.Category, &a.TotalQuestions, &a.CorrectCount, &a.Score, &a.DurationSeconds, &a.CreatedAt); err == nil {
			attempts = append(attempts, a)
		}
	}
	_ = attRows.Close()

	catRows, err := h.DB.Query(`SELECT category, COUNT(*) FROM questions GROUP BY category ORDER BY category ASC`)
	categories := make([]gin.H, 0)
	if err == nil {
		for catRows.Next() {
			var cat string
			var cnt int
			if err := catRows.Scan(&cat, &cnt); err == nil {
				categories = append(categories, gin.H{"name": cat, "count": cnt})
			}
		}
		_ = catRows.Close()
	}

	c.JSON(http.StatusOK, gin.H{
		"student":    st,
		"progress":   progress,
		"materials":  materials,
		"attempts":   attempts,
		"categories": categories,
	})
}

// ToggleMaterialProgress menandai atau membatalkan status selesai belajar pada suatu bab.
func (h *Handler) ToggleMaterialProgress(c *gin.Context) {
	studentID, ok := h.currentStudentID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi siswa tidak aktif"})
		return
	}
	matID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID materi tidak valid"})
		return
	}

	var exists int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM material_progress WHERE student_id = ? AND material_id = ?`, studentID, matID).Scan(&exists)
	completed := false
	if exists > 0 {
		_, _ = h.DB.Exec(`DELETE FROM material_progress WHERE student_id = ? AND material_id = ?`, studentID, matID)
	} else {
		_, _ = h.DB.Exec(`INSERT INTO material_progress (student_id, material_id) VALUES (?, ?)`, studentID, matID)
		completed = true
	}

	progress, _ := h.computeProgress(studentID)
	c.JSON(http.StatusOK, gin.H{"completed": completed, "progress": progress})
}

// StartQuiz mengambil soal acak tanpa menyertakan kunci jawaban.
func (h *Handler) StartQuiz(c *gin.Context) {
	if _, ok := h.currentStudentID(c); !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Silakan masuk dengan nama dan kelas terlebih dahulu"})
		return
	}

	mode := c.DefaultQuery("mode", "latihan")
	if mode != "latihan" && mode != "tryout" {
		mode = "latihan"
	}
	category := strings.TrimSpace(c.DefaultQuery("category", "Semua"))
	onlyAlt := c.DefaultQuery("only_alternative", "false") == "true"

	limit := 10
	if raw := c.Query("count"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 50 {
			limit = n
		}
	} else if mode == "tryout" {
		limit = 25
	}

	query := `SELECT id, category, difficulty, is_alternative, stimulus, question_text, option_a, option_b, option_c, option_d, option_e FROM questions WHERE 1=1`
	args := make([]any, 0)
	if category != "" && category != "Semua" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	if onlyAlt {
		query += ` AND is_alternative = 1`
	}
	query += ` ORDER BY RANDOM() LIMIT ?`
	args = append(args, limit)

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat soal"})
		return
	}
	defer rows.Close()

	questions := make([]models.StudentQuestion, 0)
	for rows.Next() {
		var q models.StudentQuestion
		var alt int
		if err := rows.Scan(&q.ID, &q.Category, &q.Difficulty, &alt, &q.Stimulus, &q.QuestionText, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD, &q.OptionE); err == nil {
			q.IsAlternative = alt == 1
			questions = append(questions, q)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"mode":      mode,
		"category":  category,
		"questions": questions,
	})
}

func resolveExplanation(category, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		return trimmed
	}
	switch category {
	case "Computational Thinking":
		return "Tinjau kembali 4 pilar Berpikir Komputasional di Bab 1: Dekomposisi (memecah bagian), Pengenalan Pola (mencari kesamaan/tren), Abstraksi (menyaring inti), dan Algoritma (urutan langkah logis)."
	case "Python Dasar":
		return "Perhatikan kembali aturan variabel, tipe data (int, float, str, bool), serta urutan hitung operator di Bab 2. Coba telusuri nilai variabel baris demi baris dari atas ke bawah."
	case "Flowchart":
		return "Cek lagi bentuk dan fungsi simbol Flowchart di Bab 3 (Oval=Mulai/Selesai, Jajaran Genjang=Input/Output, Persegi Panjang=Proses, Belah Ketupat=Decision Ya/Tidak) dan telusuri panah alurnya."
	case "Literasi Digital":
		return "Ingat prinsip konten digital (keterbacaan, estetika, aksesibilitas, interaktivitas), etika HaKI (izin aset & kredit sumber), serta teknik membaca lateral di Bab 4."
	default:
		return "Pelajari kembali konsep inti pada bab materi terkait, lalu bandingkan dengan setiap pilihan jawaban secara cermat."
	}
}

// SubmitQuiz menilai jawaban siswa dan hanya mengembalikan nilai akhir serta status benar/salah (tanpa kunci).
func (h *Handler) SubmitQuiz(c *gin.Context) {
	studentID, ok := h.currentStudentID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi siswa tidak aktif"})
		return
	}

	var req struct {
		Mode            string `json:"mode"`
		Category        string `json:"category"`
		DurationSeconds int    `json:"duration_seconds"`
		Answers         []struct {
			QuestionID     int64  `json:"question_id"`
			SelectedOption string `json:"selected_option"`
		} `json:"answers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Answers) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Daftar jawaban tidak valid"})
		return
	}
	if req.Mode != "latihan" && req.Mode != "tryout" {
		req.Mode = "latihan"
	}
	if strings.TrimSpace(req.Category) == "" {
		req.Category = "Semua"
	}

	tx, err := h.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses penyimpanan nilai"})
		return
	}
	defer func() { _ = tx.Rollback() }()

	results := make([]models.AttemptAnswerResult, 0, len(req.Answers))
	correctCount := 0

	for idx, ans := range req.Answers {
		var q models.Question
		err := tx.QueryRow(`
			SELECT id, category, stimulus, question_text, option_a, option_b, option_c, option_d, option_e, correct_option, explanation
			FROM questions WHERE id = ?
		`, ans.QuestionID).Scan(
			&q.ID, &q.Category, &q.Stimulus, &q.QuestionText,
			&q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD, &q.OptionE, &q.CorrectOption, &q.Explanation,
		)
		if err != nil {
			continue
		}
		sel := strings.ToUpper(strings.TrimSpace(ans.SelectedOption))
		isCorrect := sel != "" && sel == q.CorrectOption
		if isCorrect {
			correctCount++
		}
		results = append(results, models.AttemptAnswerResult{
			Number:         idx + 1,
			QuestionID:     q.ID,
			Category:       q.Category,
			Stimulus:       q.Stimulus,
			QuestionText:   q.QuestionText,
			OptionA:        q.OptionA,
			OptionB:        q.OptionB,
			OptionC:        q.OptionC,
			OptionD:        q.OptionD,
			OptionE:        q.OptionE,
			SelectedOption: sel,
			IsCorrect:      isCorrect,
			Explanation:    resolveExplanation(q.Category, q.Explanation),
		})
	}

	totalQ := len(results)
	if totalQ == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak ada soal valid yang dinilai"})
		return
	}
	score := math.Round((float64(correctCount)/float64(totalQ))*1000) / 10

	res, err := tx.Exec(`
		INSERT INTO quiz_attempts (student_id, mode, category, total_questions, correct_count, score, duration_seconds)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, studentID, req.Mode, req.Category, totalQ, correctCount, score, req.DurationSeconds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan riwayat nilai"})
		return
	}
	attemptID, _ := res.LastInsertId()

	stmt, err := tx.Prepare(`INSERT INTO quiz_answers (attempt_id, question_id, selected_option, is_correct) VALUES (?, ?, ?, ?)`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail jawaban"})
		return
	}
	defer stmt.Close()

	for _, r := range results {
		ic := 0
		if r.IsCorrect {
			ic = 1
		}
		if _, err := stmt.Exec(attemptID, r.QuestionID, r.SelectedOption, ic); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan butir jawaban"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan penyimpanan nilai"})
		return
	}

	var attempt models.QuizAttempt
	_ = h.DB.QueryRow(`
		SELECT id, student_id, mode, category, total_questions, correct_count, score, duration_seconds, created_at
		FROM quiz_attempts WHERE id = ?
	`, attemptID).Scan(
		&attempt.ID, &attempt.StudentID, &attempt.Mode, &attempt.Category,
		&attempt.TotalQuestions, &attempt.CorrectCount, &attempt.Score, &attempt.DurationSeconds, &attempt.CreatedAt,
	)

	progress, _ := h.computeProgress(studentID)
	c.JSON(http.StatusOK, gin.H{
		"attempt":  attempt,
		"results":  results,
		"progress": progress,
	})
}

// GetAttemptDetail menampilkan detail riwayat nilai siswa (hanya status benar/salah, tanpa kunci jawaban).
func (h *Handler) GetAttemptDetail(c *gin.Context) {
	studentID, ok := h.currentStudentID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi siswa tidak aktif"})
		return
	}
	attemptID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID riwayat tidak valid"})
		return
	}

	var attempt models.QuizAttempt
	err = h.DB.QueryRow(`
		SELECT id, student_id, mode, category, total_questions, correct_count, score, duration_seconds, created_at
		FROM quiz_attempts WHERE id = ? AND student_id = ?
	`, attemptID, studentID).Scan(
		&attempt.ID, &attempt.StudentID, &attempt.Mode, &attempt.Category,
		&attempt.TotalQuestions, &attempt.CorrectCount, &attempt.Score, &attempt.DurationSeconds, &attempt.CreatedAt,
	)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Riwayat nilai tidak ditemukan"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca riwayat nilai"})
		return
	}

	rows, err := h.DB.Query(`
		SELECT q.id, q.category, q.stimulus, q.question_text, q.option_a, q.option_b, q.option_c, q.option_d, q.option_e, q.explanation,
		       qa.selected_option, qa.is_correct
		FROM quiz_answers qa
		JOIN questions q ON q.id = qa.question_id
		WHERE qa.attempt_id = ?
		ORDER BY qa.id ASC
	`, attemptID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca detail jawaban"})
		return
	}
	defer rows.Close()

	results := make([]models.AttemptAnswerResult, 0)
	num := 1
	for rows.Next() {
		var r models.AttemptAnswerResult
		var ic int
		var rawExp string
		if err := rows.Scan(
			&r.QuestionID, &r.Category, &r.Stimulus, &r.QuestionText,
			&r.OptionA, &r.OptionB, &r.OptionC, &r.OptionD, &r.OptionE, &rawExp,
			&r.SelectedOption, &ic,
		); err == nil {
			r.Number = num
			r.IsCorrect = ic == 1
			r.Explanation = resolveExplanation(r.Category, rawExp)
			results = append(results, r)
			num++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"attempt": attempt,
		"results": results,
	})
}
