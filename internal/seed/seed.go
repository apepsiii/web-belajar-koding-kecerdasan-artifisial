package seed

import (
	"database/sql"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

// Run mengisi data awal (admin, materi ajar, dan 50 soal bank) jika tabel masih kosong.
func Run(conn *sql.DB) error {
	if err := seedAdmin(conn); err != nil {
		return err
	}
	if err := seedMaterials(conn); err != nil {
		return err
	}
	if err := seedQuestions(conn); err != nil {
		return err
	}
	return nil
}

func seedAdmin(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM admins`).Scan(&count); err != nil {
		return fmt.Errorf("cek admin: %w", err)
	}
	if count > 0 {
		return nil
	}

	username := os.Getenv("ADMIN_USER")
	if username == "" {
		username = "admin"
	}
	password := os.Getenv("ADMIN_PASS")
	if password == "" {
		password = "niba2026"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password admin: %w", err)
	}
	_, err = conn.Exec(`INSERT INTO admins (username, password_hash) VALUES (?, ?)`, username, string(hash))
	return err
}

func seedMaterials(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM materials`).Scan(&count); err != nil {
		return fmt.Errorf("cek materials: %w", err)
	}
	if count > 0 {
		return nil
	}

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`INSERT INTO materials (slug, chapter_order, category, title, summary, content_html) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, m := range defaultMaterials() {
		if _, err := stmt.Exec(m.Slug, m.ChapterOrder, m.Category, m.Title, m.Summary, m.ContentHTML); err != nil {
			return fmt.Errorf("insert material %s: %w", m.Slug, err)
		}
	}
	return tx.Commit()
}

func seedQuestions(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM questions`).Scan(&count); err != nil {
		return fmt.Errorf("cek questions: %w", err)
	}
	if count > 0 {
		// Lengkapi explanation pada soal bawaan jika database lama belum memilikinya.
		tx, err := conn.Begin()
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		stmt, err := tx.Prepare(`UPDATE questions SET explanation = ? WHERE question_text = ? AND COALESCE(TRIM(explanation), '') = ''`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, q := range defaultQuestions() {
			if q.Explanation != "" {
				if _, err := stmt.Exec(q.Explanation, q.QuestionText); err != nil {
					return fmt.Errorf("backfill explanation: %w", err)
				}
			}
		}
		return tx.Commit()
	}

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`INSERT INTO questions (category, difficulty, is_alternative, stimulus, question_text, option_a, option_b, option_c, option_d, option_e, correct_option, explanation) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, q := range defaultQuestions() {
		alt := 0
		if q.IsAlternative {
			alt = 1
		}
		if _, err := stmt.Exec(
			q.Category, q.Difficulty, alt, q.Stimulus, q.QuestionText,
			q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.OptionE, q.CorrectOption, q.Explanation,
		); err != nil {
			return fmt.Errorf("insert question: %w", err)
		}
	}
	return tx.Commit()
}
