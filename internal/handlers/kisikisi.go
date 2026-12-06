package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"koding-learn/internal/models"
)

type topicBlueprintMeta struct {
	Category     string
	ChapterLabel string
	Description  string
	Indicators   []models.KisiKisiIndicator
}

var defaultTopicBlueprints = []topicBlueprintMeta{
	{
		Category:     "Computational Thinking",
		ChapterLabel: "Bab 1 · Berpikir Komputasional",
		Description:  "Mengukur pemahaman kerangka berpikir sistematis untuk memecah masalah kompleks menjadi langkah solusi yang logis.",
		Indicators: []models.KisiKisiIndicator{
			{
				Code:       "CT-01",
				Level:      "LOTS",
				Competency: "Menjelaskan pengertian berpikir komputasional, algoritma, pseudocode, model, serta membedakan pembelajaran unplugged dan plugged.",
				FocusTip:   "Pahami perbedaan istilah inti (algoritma vs pseudocode vs model) dan contoh aktivitas tanpa komputer.",
			},
			{
				Code:       "CT-02",
				Level:      "LOTS",
				Competency: "Mengidentifikasi fungsi empat pilar berpikir komputasional: Dekomposisi, Pengenalan Pola, Abstraksi, dan Algoritma.",
				FocusTip:   "Ingat kata kunci tiap pilar: Dekomposisi = memecah bagian, Pola = mencari kemiripan, Abstraksi = menyaring inti.",
			},
			{
				Code:       "CT-03",
				Level:      "MOTS",
				Competency: "Menerapkan pengenalan pola, dekomposisi, dan abstraksi pada studi kasus kehidupan sekolah maupun bisnis UMKM.",
				FocusTip:   "Latih membaca cerita kasus (misalnya proyek kantin atau peta digital) lalu tentukan pilar mana yang sedang dipakai.",
			},
			{
				Code:       "CT-04",
				Level:      "HOTS",
				Competency: "Mengevaluasi batasan pemanfaatan teknologi dan peran verifikasi etis manusia dalam penerapan solusi komputasional.",
				FocusTip:   "Teknologi membantu otomatisasi dan efisiensi, tetapi keputusan etis tetap wajib diverifikasi oleh manusia.",
			},
		},
	},
	{
		Category:     "Python Dasar",
		ChapterLabel: "Bab 2 · Variabel, Tipe Data & Aritmetika",
		Description:  "Mengukur kemampuan membaca kode Python dasar, aturan variabel, tipe data, prioritas operator, dan mendeteksi kesalahan tipe.",
		Indicators: []models.KisiKisiIndicator{
			{
				Code:       "PY-01",
				Level:      "LOTS",
				Competency: "Memahami konsep variabel dan membedakan penamaan variabel yang valid versus yang memicu SyntaxError.",
				FocusTip:   "Nama variabel boleh memakai huruf/angka/underscore (_), tidak boleh diawali angka, spasi, tanda minus (-), atau kata kunci (class).",
			},
			{
				Code:       "PY-02",
				Level:      "LOTS",
				Competency: "Mengklasifikasikan tipe data dasar Python: int, float, str, dan bool (True/False).",
				FocusTip:   "Perhatikan tanda kutip ('...' atau \"...\") menandakan str walaupun isinya angka, sedangkan koma desimal memakai titik.",
			},
			{
				Code:       "PY-03",
				Level:      "MOTS",
				Competency: "Menelusuri output operasi aritmetika (*, +, -, %), prioritas operator (tanda kurung & perkalian lebih dulu), serta pembaruan nilai variabel bertahap.",
				FocusTip:   "Ingat urutan hitung (kurung -> kali/bagi/modulo -> tambah/kurang) dan modulo (%) menghasilkan sisa bagi.",
			},
			{
				Code:       "PY-04",
				Level:      "HOTS",
				Competency: "Menganalisis penyebab TypeError saat menggabungkan int dengan str dan menentukan konversi tipe yang tepat (int() atau str()).",
				FocusTip:   "Angka (int) dan teks (str) tidak bisa langsung dijumlahkan dengan + sebelum disamakan tipenya.",
			},
		},
	},
	{
		Category:     "Flowchart",
		ChapterLabel: "Bab 3 · Membaca & Membuat Flowchart",
		Description:  "Mengukur ketepatan mengenali fungsi simbol flowchart standar, menyusun urutan alur logis, dan menemukan bug percabangan.",
		Indicators: []models.KisiKisiIndicator{
			{
				Code:       "FC-01",
				Level:      "LOTS",
				Competency: "Mengidentifikasi bentuk dan fungsi 4 simbol utama flowchart: Oval (Terminator), Jajaran Genjang (Input/Output), Persegi Panjang (Process), dan Belah Ketupat (Decision).",
				FocusTip:   "Bedakan tegas antara Input/Output (jajaran genjang) dengan perhitungan rumus (persegi panjang).",
			},
			{
				Code:       "FC-02",
				Level:      "MOTS",
				Competency: "Menyusun urutan aliran langkah flowchart yang runtut untuk menyelesaikan masalah perhitungan sederhana.",
				FocusTip:   "Pola standar program berurutan selalu: Mulai -> Input data -> Proses hitung -> Tampilkan hasil -> Selesai.",
			},
			{
				Code:       "FC-03",
				Level:      "HOTS",
				Competency: "Mengevaluasi dampak logika yang salah akibat label cabang Ya dan Tidak pada simbol Decision tertukar serta merumuskan perbaikannya.",
				FocusTip:   "Uji alur flowchart memakai satu contoh angka nyata, lalu telusuri arah panah Ya vs Tidak langkah demi langkah.",
			},
		},
	},
	{
		Category:     "Literasi Digital",
		ChapterLabel: "Bab 4 & 5 · Konten Digital, HaKI & Anti-Hoaks AI",
		Description:  "Mengukur kemampuan merancang konten digital yang terbaca & etis, strategi diseminasi, kepatuhan HaKI, serta verifikasi fakta.",
		Indicators: []models.KisiKisiIndicator{
			{
				Code:       "LD-01",
				Level:      "LOTS",
				Competency: "Menjelaskan prinsip dasar pembuatan konten digital: keterbacaan, estetika visual, keterjangkauan (accessibility), interaktivitas, dan diseminasi konten.",
				FocusTip:   "Keterjangkauan (accessibility) berfokus agar konten mudah diakses beragam pengguna, termasuk penyandang disabilitas.",
			},
			{
				Code:       "LD-02",
				Level:      "MOTS",
				Competency: "Menentukan media konten interaktif dan strategi diseminasi yang efektif sesuai kebutuhan promosi atau edukasi.",
				FocusTip:   "Cocokkan format konten (video pendek, infografis, microsite interaktif) dengan kebiasaan target audiens.",
			},
			{
				Code:       "LD-03",
				Level:      "MOTS",
				Competency: "Menerapkan etika digital dan Hak atas Kekayaan Intelektual (HaKI): izin aset, pelarangan hapus watermark, kredit sumber data, dan audio bebas lisensi.",
				FocusTip:   "Selalu cantumkan sumber kutipan data dan gunakan gambar/musik yang memiliki izin atau lisensi bebas pakai.",
			},
			{
				Code:       "LD-04",
				Level:      "LOTS",
				Competency: "Mengenali ancaman deepfake serta mempraktikkan teknik membaca lateral (lateral reading) untuk memverifikasi keaslian informasi.",
				FocusTip:   "Jangan langsung percaya video/berita viral; buka tab baru dan cek kebenarannya di situs resmi atau media tepercaya.",
			},
			{
				Code:       "LD-05",
				Level:      "HOTS",
				Competency: "Menganalisis pelanggaran desain/etika pada kasus produksi konten serta menghubungkan peran Berpikir Komputasional dengan Literasi Digital di dunia kerja SMK.",
				FocusTip:   "Perhatikan kombinasi aspek teknis (kontras warna/font) dan etis (izin aset/HaKI) pada setiap studi kasus.",
			},
		},
	},
}

// GetKisiKisi mengembalikan ringkasan kisi-kisi ujian per topik berdasarkan komposisi bank soal aktif tanpa membocorkan butir soal atau kunci.
func (h *Handler) GetKisiKisi(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT category,
		       COUNT(*) AS total_cnt,
		       COALESCE(SUM(CASE WHEN is_alternative = 0 THEN 1 ELSE 0 END), 0) AS core_cnt,
		       COALESCE(SUM(CASE WHEN is_alternative = 1 THEN 1 ELSE 0 END), 0) AS alt_cnt,
		       COALESCE(SUM(CASE WHEN difficulty = 'LOTS' THEN 1 ELSE 0 END), 0) AS lots_cnt,
		       COALESCE(SUM(CASE WHEN difficulty = 'MOTS' THEN 1 ELSE 0 END), 0) AS mots_cnt,
		       COALESCE(SUM(CASE WHEN difficulty = 'HOTS' THEN 1 ELSE 0 END), 0) AS hots_cnt
		FROM questions
		GROUP BY category
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat ringkasan kisi-kisi"})
		return
	}

	type catStats struct {
		Total int
		Core  int
		Alt   int
		Lots  int
		Mots  int
		Hots  int
	}
	statsByCat := make(map[string]catStats)
	for rows.Next() {
		var cat string
		var st catStats
		if err := rows.Scan(&cat, &st.Total, &st.Core, &st.Alt, &st.Lots, &st.Mots, &st.Hots); err == nil {
			statsByCat[cat] = st
		}
	}
	_ = rows.Close()

	topics := make([]models.KisiKisiTopic, 0, len(defaultTopicBlueprints))
	seen := make(map[string]bool)
	totalQ, totalCore, totalAlt := 0, 0, 0
	totalLots, totalMots, totalHots := 0, 0, 0

	for _, bp := range defaultTopicBlueprints {
		st := statsByCat[bp.Category]
		seen[bp.Category] = true
		topics = append(topics, models.KisiKisiTopic{
			Category:     bp.Category,
			ChapterLabel: bp.ChapterLabel,
			Description:  bp.Description,
			TotalCount:   st.Total,
			CoreCount:    st.Core,
			AltCount:     st.Alt,
			LotsCount:    st.Lots,
			MotsCount:    st.Mots,
			HotsCount:    st.Hots,
			Indicators:   bp.Indicators,
		})
		totalQ += st.Total
		totalCore += st.Core
		totalAlt += st.Alt
		totalLots += st.Lots
		totalMots += st.Mots
		totalHots += st.Hots
	}

	// Sertakan kategori tambahan jika admin menambah topik baru di luar 4 topik awal.
	for cat, st := range statsByCat {
		if seen[cat] {
			continue
		}
		topics = append(topics, models.KisiKisiTopic{
			Category:     cat,
			ChapterLabel: "Topik Tambahan",
			Description:  "Topik soal tambahan yang dikelola oleh guru/admin pada bank soal.",
			TotalCount:   st.Total,
			CoreCount:    st.Core,
			AltCount:     st.Alt,
			LotsCount:    st.Lots,
			MotsCount:    st.Mots,
			HotsCount:    st.Hots,
			Indicators: []models.KisiKisiIndicator{
				{
					Code:       "TOP-01",
					Level:      "MOTS",
					Competency: "Menguasai konsep dan latihan soal pada topik " + cat + ".",
					FocusTip:   "Pelajari materi ajar terkait dan kerjakan latihan soal untuk topik ini.",
				},
			},
		})
		totalQ += st.Total
		totalCore += st.Core
		totalAlt += st.Alt
		totalLots += st.Lots
		totalMots += st.Mots
		totalHots += st.Hots
	}

	c.JSON(http.StatusOK, gin.H{
		"summary": gin.H{
			"total_questions": totalQ,
			"core_questions":  totalCore,
			"alt_questions":   totalAlt,
			"lots_count":      totalLots,
			"mots_count":      totalMots,
			"hots_count":      totalHots,
			"question_format": "Pilihan Ganda (Opsi A–E)",
			"tryout_packages": []string{"25 Soal (45 Menit)", "30 Soal (60 Menit)", "50 Soal Lengkap (90 Menit)"},
		},
		"topics": topics,
	})
}
