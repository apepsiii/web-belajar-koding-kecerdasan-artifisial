package models

// Student merepresentasikan peserta didik yang masuk melalui nama dan kelas.
type Student struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ClassName string `json:"class_name"`
	CreatedAt string `json:"created_at"`
}

// Material merepresentasikan satu bab/modul materi ajar.
type Material struct {
	ID           int64  `json:"id"`
	Slug         string `json:"slug"`
	ChapterOrder int    `json:"chapter_order"`
	Category     string `json:"category"`
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	ContentHTML  string `json:"content_html"`
	Completed    bool   `json:"completed"`
}

// Question merepresentasikan butir soal pilihan ganda A-E di bank soal.
// Catatan: CorrectOption tidak pernah dikirim ke endpoint siswa publik.
type Question struct {
	ID            int64  `json:"id"`
	Category      string `json:"category"`
	Difficulty    string `json:"difficulty"`
	IsAlternative bool   `json:"is_alternative"`
	Stimulus      string `json:"stimulus"`
	QuestionText  string `json:"question_text"`
	OptionA       string `json:"option_a"`
	OptionB       string `json:"option_b"`
	OptionC       string `json:"option_c"`
	OptionD       string `json:"option_d"`
	OptionE       string `json:"option_e"`
	CorrectOption string `json:"correct_option,omitempty"`
	Explanation   string `json:"explanation,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
}

// StudentQuestion adalah representasi soal aman tanpa kunci jawaban untuk siswa.
type StudentQuestion struct {
	ID            int64  `json:"id"`
	Category      string `json:"category"`
	Difficulty    string `json:"difficulty"`
	IsAlternative bool   `json:"is_alternative"`
	Stimulus      string `json:"stimulus"`
	QuestionText  string `json:"question_text"`
	OptionA       string `json:"option_a"`
	OptionB       string `json:"option_b"`
	OptionC       string `json:"option_c"`
	OptionD       string `json:"option_d"`
	OptionE       string `json:"option_e"`
}

// QuizAttempt menyimpan ringkasan satu sesi latihan atau tryout siswa.
type QuizAttempt struct {
	ID              int64   `json:"id"`
	StudentID       int64   `json:"student_id"`
	StudentName     string  `json:"student_name,omitempty"`
	ClassName       string  `json:"class_name,omitempty"`
	Mode            string  `json:"mode"`
	Category        string  `json:"category"`
	TotalQuestions  int     `json:"total_questions"`
	CorrectCount    int     `json:"correct_count"`
	Score           float64 `json:"score"`
	DurationSeconds int     `json:"duration_seconds"`
	CreatedAt       string  `json:"created_at"`
}

// AttemptAnswerResult hanya menampilkan pilihan siswa dan status benar/salah (tanpa kunci).
type AttemptAnswerResult struct {
	Number         int    `json:"number"`
	QuestionID     int64  `json:"question_id"`
	Category       string `json:"category"`
	Stimulus       string `json:"stimulus"`
	QuestionText   string `json:"question_text"`
	OptionA        string `json:"option_a"`
	OptionB        string `json:"option_b"`
	OptionC        string `json:"option_c"`
	OptionD        string `json:"option_d"`
	OptionE        string `json:"option_e"`
	SelectedOption string `json:"selected_option"`
	IsCorrect      bool   `json:"is_correct"`
	Explanation    string `json:"explanation"`
}

// StudentProgress merangkum capaian belajar, latihan, dan tryout siswa.
type StudentProgress struct {
	TotalMaterials       int     `json:"total_materials"`
	CompletedMaterials   int     `json:"completed_materials"`
	MaterialPercent      float64 `json:"material_percent"`
	TotalQuestionsBank   int     `json:"total_questions_bank"`
	PracticedUniqueCount int     `json:"practiced_unique_count"`
	PracticePercent      float64 `json:"practice_percent"`
	TotalAttempts        int     `json:"total_attempts"`
	BestTryoutScore      float64 `json:"best_tryout_score"`
	LastScore            float64 `json:"last_score"`
}

// KisiKisiIndicator menjelaskan satu indikator kompetensi yang diujikan tanpa membocorkan butir soal.
type KisiKisiIndicator struct {
	Code       string `json:"code"`
	Level      string `json:"level"`
	Competency string `json:"competency"`
	FocusTip   string `json:"focus_tip"`
}

// KisiKisiTopic merangkum statistik soal dan daftar indikator per topik untuk halaman kisi-kisi siswa.
type KisiKisiTopic struct {
	Category      string              `json:"category"`
	ChapterLabel  string              `json:"chapter_label"`
	Description   string              `json:"description"`
	TotalCount    int                 `json:"total_count"`
	CoreCount     int                 `json:"core_count"`
	AltCount      int                 `json:"alt_count"`
	LotsCount     int                 `json:"lots_count"`
	MotsCount     int                 `json:"mots_count"`
	HotsCount     int                 `json:"hots_count"`
	Indicators    []KisiKisiIndicator `json:"indicators"`
}
