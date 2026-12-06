package seed

import "koding-learn/internal/models"

func defaultQuestions() []models.Question {
	return []models.Question{
		// ===== COMPUTATIONAL THINKING (1-10 Inti) =====
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Kerangka berpikir sistematis yang menggabungkan dekomposisi, pengenalan pola, abstraksi, dan perancangan algoritma untuk merumuskan solusi permasalahan kompleks disebut ....",
			OptionA:       "Pemrograman visual", OptionB: "Berpikir komputasional", OptionC: "Kecerdasan artifisial", OptionD: "Analisis mahadata", OptionE: "Diseminasi digital",
			CorrectOption: "B",
		},
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Dalam computational thinking, langkah memecah suatu masalah besar dan rumit menjadi bagian-bagian kecil agar lebih mudah dikelola disebut ....",
			OptionA:       "Abstraksi", OptionB: "Algoritma", OptionC: "Dekomposisi", OptionD: "Simulasi", OptionE: "Kompilasi",
			CorrectOption: "C",
		},
		{
			Category: "Computational Thinking", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Seorang siswa mengamati data keluhan pelanggan toko sekolah setiap akhir bulan dan menemukan bahwa keterlambatan pengiriman selalu meningkat saat hari libur nasional. Proses dalam berpikir komputasional yang sedang dilakukan siswa tersebut adalah ....",
			OptionA:       "Pengenalan pola", OptionB: "Dekomposisi", OptionC: "Abstraksi", OptionD: "Debugging", OptionE: "Prototyping",
			CorrectOption: "A",
		},
		{
			Category: "Computational Thinking", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Saat merancang denah jalur evakuasi kebakaran sekolah, tim proyek hanya menampilkan letak pintu darurat, tangga, dan titik kumpul, serta mengabaikan warna cat dinding atau merek meja kelas. Prinsip computational thinking yang diterapkan adalah ....",
			OptionA:       "Dekomposisi", OptionB: "Pengenalan pola", OptionC: "Iterasi", OptionD: "Abstraksi", OptionE: "Klasifikasi",
			CorrectOption: "D",
		},
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Urutan langkah-langkah logis dan sistematis yang disusun untuk menyelesaikan suatu masalah tertentu, baik oleh manusia maupun mesin komputasi, disebut ....",
			OptionA:       "Variabel", OptionB: "Dataset", OptionC: "Pseudocode", OptionD: "Hardware", OptionE: "Algoritma",
			CorrectOption: "E",
		},
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Notasi informal atau bahasa sederhana yang ditulis menyerupai instruksi terstruktur agar algoritma mudah dipahami manusia sebelum dikodekan menjadi program adalah ....",
			OptionA:       "Compiler", OptionB: "Flowchart", OptionC: "Pseudocode", OptionD: "Library", OptionE: "Debugger",
			CorrectOption: "C",
		},
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Pembelajaran berpikir komputasional di kelas yang dilakukan tanpa menggunakan perangkat komputer atau gawai, misalnya memakai kartu instruksi atau kertas mind map, termasuk dalam moda ....",
			OptionA:       "Plugged", OptionB: "Unplugged", OptionC: "Online-based", OptionD: "Hybrid cloud", OptionE: "Real-time",
			CorrectOption: "B",
		},
		{
			Category: "Computational Thinking", Difficulty: "HOTS", IsAlternative: false,
			QuestionText:  "Pernyataan berikut yang BUKAN merupakan tujuan penerapan berpikir komputasional dalam memecahkan masalah kompleks sehari-hari adalah ....",
			OptionA:       "Merumuskan solusi secara logis dan sistematis", OptionB: "Menemukan kesamaan pola dari kumpulan data", OptionC: "Menyaring informasi inti dari hal yang tidak relevan", OptionD: "Menyerahkan seluruh keputusan etis tanpa verifikasi manusia", OptionE: "Menyusun langkah penyelesaian yang dapat dijalankan komputer",
			CorrectOption: "D",
		},
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Dalam berpikir komputasional, representasi sederhana yang menggambarkan inti persoalan atau proses agar solusi lebih mudah dipahami sebelum dibuat program disebut ....",
			OptionA:       "Model", OptionB: "Dataset", OptionC: "Hardware", OptionD: "Server", OptionE: "Enkripsi",
			CorrectOption: "A",
		},
		{
			Category: "Computational Thinking", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Contoh penerapan solusi berbasis teknologi untuk mengatasi masalah kemacetan dan penumpukan sampah di perkotaan sesuai materi Bab I adalah ....",
			OptionA:       "Pemasangan papan iklan digital di setiap persimpangan jalan", OptionB: "Aplikasi pemilahan sampah berbasis machine learning dan sistem transportasi cerdas", OptionC: "Penghentian seluruh aktivitas transportasi umum pada akhir pekan", OptionD: "Pemindahan seluruh permukiman penduduk ke luar wilayah kota", OptionE: "Penggantian seluruh transaksi tunai dengan kartu pelajar",
			CorrectOption: "B",
		},

		// ===== PYTHON DASAR (11-21 Inti) =====
		{
			Category: "Python Dasar", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Dalam pemrograman Python, wadah atau nama simbolis di memori komputer yang digunakan untuk menyimpan suatu nilai yang dapat berubah selama program berjalan disebut ....",
			OptionA:       "Operator", OptionB: "Komentar", OptionC: "Modul", OptionD: "Output", OptionE: "Variabel",
			CorrectOption: "E",
		},
		{
			Category: "Python Dasar", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Manakah penulisan nama variabel di Python berikut ini yang VALID (tidak menimbulkan SyntaxError)?",
			OptionA:       "1nilai_siswa", OptionB: "nilai siswa", OptionC: "nilai_siswa", OptionD: "nilai-siswa", OptionE: "class",
			CorrectOption: "C",
		},
		{
			Category: "Python Dasar", Difficulty: "LOTS", IsAlternative: false,
			Stimulus:      "umur = 16\nberat = 52.5\nnama = \"Sinta\"",
			QuestionText:  "Tipe data masing-masing variabel umur, berat, dan nama pada kode Python di atas secara berurutan adalah ....",
			OptionA:       "str, int, float", OptionB: "int, float, str", OptionC: "float, int, str", OptionD: "int, str, float", OptionE: "bool, float, str",
			CorrectOption: "B",
		},
		{
			Category: "Python Dasar", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Tipe data di Python yang paling tepat digunakan untuk menyimpan data nilai boolean seperti status kelulusan (True atau False) adalah ....",
			OptionA:       "bool", OptionB: "float", OptionC: "str", OptionD: "int", OptionE: "char",
			CorrectOption: "A",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: false,
			Stimulus:      "harga = 12000\njumlah = 4\ntotal = harga * jumlah\nprint(total)",
			QuestionText:  "Output yang ditampilkan di layar ketika kode Python di atas dijalankan adalah ....",
			OptionA:       "3000", OptionB: "12004", OptionC: "16000", OptionD: "48000", OptionE: "Error",
			CorrectOption: "D",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Dalam Python, operator aritmetika % (modulo) berfungsi untuk menghitung sisa hasil bagi. Hasil dari 17 % 5 adalah ....",
			OptionA:       "3", OptionB: "3.4", OptionC: "12", OptionD: "22", OptionE: "2",
			CorrectOption: "E",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: false,
			Stimulus:      "hasil = 10 + 4 * 2\nprint(hasil)",
			QuestionText:  "Nilai hasil yang dicetak sesuai aturan prioritas operator Python adalah ....",
			OptionA:       "16", OptionB: "18", OptionC: "24", OptionD: "28", OptionE: "80",
			CorrectOption: "B",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: false,
			Stimulus:      "saldo = 50000\nsaldo = saldo + 25000\nsaldo = saldo - 10000\nprint(saldo)",
			QuestionText:  "Nilai akhir variabel saldo yang tampil pada kode Python di atas adalah ....",
			OptionA:       "15000", OptionB: "40000", OptionC: "50000", OptionD: "65000", OptionE: "75000",
			CorrectOption: "D",
		},
		{
			Category: "Python Dasar", Difficulty: "HOTS", IsAlternative: false,
			Stimulus:      "angka = 10\nhuruf = 'A'\nhasil = angka + huruf\nprint(hasil)",
			QuestionText:  "Apa yang terjadi ketika program Python di atas dijalankan?",
			OptionA:       "Mencetak 10A di layar", OptionB: "Mencetak 75 di layar", OptionC: "Terjadi TypeError karena tipe data int tidak dapat langsung dijumlahkan dengan str (karakter)", OptionD: "Variabel angka otomatis berubah menjadi '10'", OptionE: "Nilai hasil bernilai 0 tanpa pesan kesalahan",
			CorrectOption: "C",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: false,
			Stimulus:      "a = \"10\"\nb = 5",
			QuestionText:  "Agar operasi penjumlahan dua nilai pada kode Python di atas menghasilkan angka 15 tanpa terjadi error, penulisan perintah yang benar adalah ....",
			OptionA:       "print(a + b)", OptionB: "print(int(a) + b)", OptionC: "print(str(a) + b)", OptionD: "print(a + str(b))", OptionE: "print(bool(a) + b)",
			CorrectOption: "B",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: false,
			Stimulus:      "panjang = 8\nlebar = 5\nluas = panjang * lebar\nkeliling = 2 * (panjang + lebar)\nprint(luas, keliling)",
			QuestionText:  "Output yang ditampilkan oleh program Python di atas adalah ....",
			OptionA:       "13 40", OptionB: "40 13", OptionC: "40 26", OptionD: "26 40", OptionE: "80 26",
			CorrectOption: "C",
		},

		// ===== FLOWCHART (22-28 Inti) =====
		{
			Category: "Flowchart", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Bagan visual yang menggunakan simbol-simbol standar untuk menggambarkan urutan langkah dan aliran proses suatu algoritma secara sistematis disebut ....",
			OptionA:       "Flowchart", OptionB: "Pseudocode", OptionC: "Spreadsheet", OptionD: "Wireframe", OptionE: "Mind map",
			CorrectOption: "A",
		},
		{
			Category: "Flowchart", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Pada pembuatan flowchart, simbol Terminator yang berbentuk oval atau kapsul berfungsi untuk ....",
			OptionA:       "Menunjukkan operasi perhitungan aritmetika", OptionB: "Mengambil keputusan bercabang berdasarkan kondisi", OptionC: "Membaca masukan data dari papan ketik", OptionD: "Menandai titik awal (Mulai) dan akhir (Selesai) suatu alur program", OptionE: "Menghubungkan alur antarhalaman yang berbeda",
			CorrectOption: "D",
		},
		{
			Category: "Flowchart", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Untuk menggambarkan proses perhitungan rumus seperti total = harga * jumlah di dalam flowchart, simbol yang tepat digunakan adalah ....",
			OptionA:       "Oval (Terminator)", OptionB: "Belah ketupat (Decision)", OptionC: "Jajaran genjang (Input/Output)", OptionD: "Lingkaran kecil (Connector)", OptionE: "Persegi panjang (Process)",
			CorrectOption: "E",
		},
		{
			Category: "Flowchart", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Simbol Input/Output pada flowchart yang digunakan untuk menunjukkan proses menerima masukan data dari pengguna atau menampilkan hasil ke layar memiliki bentuk ....",
			OptionA:       "Persegi panjang", OptionB: "Jajaran genjang", OptionC: "Belah ketupat", OptionD: "Segitiga sama sisi", OptionE: "Oval memanjang",
			CorrectOption: "B",
		},
		{
			Category: "Flowchart", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Sebuah simbol flowchart berbentuk belah ketupat (diamond) bertuliskan kondisi nilai >= 75 memiliki dua cabang keluar berlabel Ya dan Tidak. Fungsi simbol tersebut adalah ....",
			OptionA:       "Menyimpan nilai variabel ke memori permanen", OptionB: "Mengakhiri seluruh proses program secara paksa", OptionC: "Mengambil keputusan atau percabangan alur berdasarkan kondisi logika", OptionD: "Menampilkan teks hasil cetak ke printer", OptionE: "Menunjukkan arah arus data menuju simbol berikutnya",
			CorrectOption: "C",
		},
		{
			Category: "Flowchart", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Urutan langkah flowchart yang benar untuk menghitung luas persegi panjang adalah ....",
			OptionA:       "Mulai -> Hitung luas -> Input panjang & lebar -> Tampilkan luas -> Selesai", OptionB: "Mulai -> Input panjang & lebar -> Hitung luas = panjang * lebar -> Tampilkan luas -> Selesai", OptionC: "Input panjang & lebar -> Mulai -> Tampilkan luas -> Hitung luas -> Selesai", OptionD: "Mulai -> Tampilkan luas -> Hitung luas -> Input panjang & lebar -> Selesai", OptionE: "Mulai -> Cek kondisi luas > 0 -> Selesai -> Hitung luas",
			CorrectOption: "B",
		},
		{
			Category: "Flowchart", Difficulty: "HOTS", IsAlternative: false,
			Stimulus:      "Seorang siswa membuat flowchart penentuan kelulusan dengan syarat lulus adalah nilai >= 75. Namun pada simbol Decision (nilai >= 75), cabang Ya justru dihubungkan ke output Tidak Lulus dan cabang Tidak dihubungkan ke output Lulus.",
			QuestionText:  "Jika siswa memperoleh nilai 82, dampak kesalahan logika pada flowchart tersebut dan perbaikannya adalah ....",
			OptionA:       "Program berhenti sebelum membaca nilai sehingga simbol Decision harus dihapus", OptionB: "Siswa dinyatakan Tidak Lulus sehingga label cabang Ya dan Tidak harus ditukar posisinya", OptionC: "Nilai 82 otomatis berubah menjadi 75 saat melewati simbol Terminator", OptionD: "Program tetap benar karena nilai 82 lebih besar dari 75", OptionE: "Simbol Process harus diganti menjadi jajaran genjang agar nilai terbaca",
			CorrectOption: "B",
		},

		// ===== LITERASI DIGITAL (29-40 Inti) =====
		{
			Category: "Literasi Digital", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Seorang siswa jurusan Pemasaran ingin membuat media promosi produk minuman sehat yang mengajak calon pembeli mencoba kuis singkat memilih varian rasa sesuai kebutuhan mereka. Jenis konten digital yang paling sesuai adalah ....",
			OptionA:       "Konten audio radio offline", OptionB: "Konten interaktif (microsite/aplikasi mini)", OptionC: "Dokumen teks tanpa gambar", OptionD: "Rekaman suara narasi berdurasi 30 menit", OptionE: "Grafik batang statis hitam-putih",
			CorrectOption: "B",
		},
		{
			Category: "Literasi Digital", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Dalam prinsip dasar pembuatan konten digital, aspek yang menilai seberapa mudah tulisan dan isi informasi dipahami oleh audiens melalui pemilihan font, ukuran huruf, dan kontras warna disebut ....",
			OptionA:       "Interaktivitas", OptionB: "Keterjangkauan", OptionC: "Monetisasi", OptionD: "Keterbacaan", OptionE: "Enkripsi",
			CorrectOption: "D",
		},
		{
			Category: "Literasi Digital", Difficulty: "HOTS", IsAlternative: false,
			QuestionText:  "Desainer poster pengumuman sekolah memilih warna latar belakang biru tua dengan teks berwarna biru muda yang hampir sama, serta memakai lima jenis huruf dekoratif berbeda dalam satu halaman. Prinsip produksi konten digital yang paling dilanggar oleh desain tersebut adalah ....",
			OptionA:       "Keamanan digital dan hak cipta", OptionB: "Kecepatan unggah dan kompresi file", OptionC: "Keterbacaan dan estetika visual", OptionD: "Interaktivitas dan pemrograman blok", OptionE: "Redundansi data dan normalisasi",
			CorrectOption: "C",
		},
		{
			Category: "Literasi Digital", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Prinsip keterjangkauan (accessibility) dalam pembuatan konten multimedia berarti konten tersebut dirancang agar ....",
			OptionA:       "Hanya dapat diakses oleh pengguna dengan perangkat mahal", OptionB: "Menggunakan ukuran berkas sebesar mungkin agar tampak tajam", OptionC: "Dapat diakses dan dipahami oleh beragam pengguna, termasuk penyandang disabilitas", OptionD: "Wajib berbayar untuk menjaga kualitas eksklusif pembuatnya", OptionE: "Selalu berisi animasi berat dan efek suara keras otomatis",
			CorrectOption: "C",
		},
		{
			Category: "Literasi Digital", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Menambahkan tombol navigasi, tautan yang dapat diklik, kolom komentar, atau kuis responsif pada sajian multimedia merupakan penerapan prinsip ....",
			OptionA:       "Dekomposisi", OptionB: "Estetika statis", OptionC: "Interaktivitas", OptionD: "Periodisasi", OptionE: "Abstraksi",
			CorrectOption: "C",
		},
		{
			Category: "Literasi Digital", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Dalam konteks konten digital, kegiatan menyebarluaskan ide, gagasan, atau produk digital kepada banyak orang melalui laman web, media sosial, email, maupun platform berbagi video disebut ....",
			OptionA:       "Diseminasi konten", OptionB: "Dekomposisi konten", OptionC: "Enkripsi konten", OptionD: "Kompilasi konten", OptionE: "Kalibrasi konten",
			CorrectOption: "A",
		},
		{
			Category: "Literasi Digital", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Sebuah organisasi sosial ingin menyebarluaskan kampanye pengurangan sampah plastik kepada pelajar SMA/SMK secara cepat dengan jangkauan luas dan tampilan visual menarik. Strategi diseminasi konten yang paling relevan adalah ....",
			OptionA:       "Mencetak brosur teks panjang tanpa gambar lalu menyimpannya di gudang", OptionB: "Mengunggah video pendek dan infografis ke media sosial dengan tagar relevan", OptionC: "Mengirimkan berkas basis data SQL mentah melalui surat elektronik massal", OptionD: "Membagikan kode sumber program C++ tanpa penjelasan manfaatnya", OptionE: "Menyimpan materi kampanye secara lokal di flashdisk pribadi tanpa diunggah",
			CorrectOption: "B",
		},
		{
			Category: "Literasi Digital", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Sebelum mengunggah sebuah infografis produk ke akun media sosial resmi sekolah, siswa menemukan foto berwatermark milik fotografer lain di internet dan langsung memakainya tanpa izin serta menghapus watermark tersebut. Tindakan siswa tersebut melanggar ....",
			OptionA:       "Hak atas Kekayaan Intelektual (HaKI)", OptionB: "Prinsip keterbacaan tipografi", OptionC: "Standar protokol jaringan nirkabel", OptionD: "Teknik perancangan algoritma terstruktur", OptionE: "Konsep optimasi ukuran berkas gambar",
			CorrectOption: "A",
		},
		{
			Category: "Literasi Digital", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Di era kecerdasan artifisial, terdapat ancaman penyalahgunaan konten berupa video atau audio yang dimanipulasi sehingga tampak sangat realistis menampilkan tokoh terkenal seolah-olah mengucapkan sesuatu yang tidak pernah ia katakan. Teknologi manipulatif tersebut dikenal dengan istilah ....",
			OptionA:       "Phishing", OptionB: "Deepfake", OptionC: "Pseudocode", OptionD: "Flowchart", OptionE: "Malware",
			CorrectOption: "B",
		},
		{
			Category: "Literasi Digital", Difficulty: "LOTS", IsAlternative: false,
			QuestionText:  "Untuk mencegah tertipu berita bohong atau konten AI manipulatif saat membaca informasi di internet, seseorang perlu menerapkan membaca lateral (lateral reading). Langkah utama dalam teknik membaca lateral adalah ....",
			OptionA:       "Membaca satu artikel berulang kali dari atas ke bawah tanpa membuka sumber lain", OptionB: "Langsung membagikan tautan ke grup pesan agar teman ikut menilai", OptionC: "Memercayai informasi sepenuhnya jika tampilan situs webnya terlihat rapi", OptionD: "Mengecek siapa pembuatnya, bukti faktanya, dan membandingkan dengan sumber tepercaya lain", OptionE: "Hanya membaca judul berita utama dan kolom komentar warganet",
			CorrectOption: "D",
		},
		{
			Category: "Literasi Digital", Difficulty: "MOTS", IsAlternative: false,
			QuestionText:  "Seorang siswa memproduksi konten video edukasi berdurasi 2 menit untuk tugas literasi digital, tetapi lupa mencantumkan sumber rujukan data statistik yang dikutip dan menggunakan musik berhak cipta tanpa lisensi. Perbaikan yang paling tepat sebelum video didiseminasikan adalah ....",
			OptionA:       "Mengunggah video dengan resolusi lebih rendah agar tidak terdeteksi", OptionB: "Menghapus seluruh narasi suara dan menggantinya dengan teks berjalan cepat", OptionC: "Mencantumkan kredit sumber data dan mengganti musik dengan audio bebas lisensi/berizin", OptionD: "Mengunci video secara pribadi selamanya dan hanya mengumpulkan judulnya", OptionE: "Mempercepat tempo musik agar algoritma platform tidak mengenalinya",
			CorrectOption: "C",
		},
		{
			Category: "Literasi Digital", Difficulty: "HOTS", IsAlternative: false,
			QuestionText:  "Hubungan yang paling tepat antara penguasaan Berpikir Komputasional dan Literasi Digital bagi siswa SMK jurusan MPLB maupun Pemasaran adalah ....",
			OptionA:       "Keduanya hanya dibutuhkan oleh teknisi jaringan dan pembuat game", OptionB: "Literasi digital menggantikan seluruh kebutuhan logika pemrograman di perusahaan", OptionC: "Berpikir komputasional hanya dipakai saat ujian, sedangkan literasi digital hanya untuk hiburan", OptionD: "Keduanya bertujuan membatasi penggunaan teknologi digital di lingkungan kerja", OptionE: "Berpikir komputasional membantu merancang solusi terstruktur, sedangkan literasi digital membantu memproduksi dan mendiseminasikan hasilnya secara etis",
			CorrectOption: "E",
		},

		// ===== 10 SOAL ALTERNATIF VARIASI (41-50) UNTUK EKSPLORASI PEMAHAMAN =====
		{
			Category: "Computational Thinking", Difficulty: "MOTS", IsAlternative: true,
			QuestionText:  "[Soal Alternatif] Tim OSIS ingin membuat aplikasi pemesanan makanan kantin. Mereka membaginya menjadi bagian daftar menu, keranjang belanja, pembayaran QRIS, dan rekap harian. Pilar berpikir komputasional yang diterapkan adalah ....",
			OptionA:       "Pengenalan pola", OptionB: "Dekomposisi", OptionC: "Abstraksi", OptionD: "Kompilasi", OptionE: "Debugging",
			CorrectOption: "B",
		},
		{
			Category: "Computational Thinking", Difficulty: "MOTS", IsAlternative: true,
			QuestionText:  "[Soal Alternatif] Pada aplikasi peta digital, sistem hanya menampilkan jalur jalan, jarak tempuh, dan titik kemacetan, tanpa menampilkan warna atap rumah atau jenis pohon di pinggir jalan. Hal ini merupakan contoh penerapan ....",
			OptionA:       "Abstraksi", OptionB: "Dekomposisi", OptionC: "Iterasi", OptionD: "Sequencing", OptionE: "Enkripsi",
			CorrectOption: "A",
		},
		{
			Category: "Python Dasar", Difficulty: "HOTS", IsAlternative: true,
			Stimulus:      "stok = 25\nsatuan = 'pcs'\nprint(stok + satuan)",
			QuestionText:  "[Soal Alternatif] Ketika kode Python di atas dijalankan, komputer menampilkan pesan kesalahan TypeError. Agar dapat mencetak teks '25pcs' tanpa error, baris ketiga harus diubah menjadi ....",
			OptionA:       "print(int(stok) + satuan)", OptionB: "print(stok + int(satuan))", OptionC: "print(str(stok) + satuan)", OptionD: "print(float(stok) + satuan)", OptionE: "print(bool(stok) + satuan)",
			CorrectOption: "C",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: true,
			Stimulus:      "nilai = (10 + 4) * 2\nsisa = nilai % 5\nprint(nilai, sisa)",
			QuestionText:  "[Soal Alternatif] Output yang ditampilkan di layar oleh kode Python di atas adalah ....",
			OptionA:       "18 3", OptionB: "28 3", OptionC: "28 5", OptionD: "18 5", OptionE: "24 4",
			CorrectOption: "B",
		},
		{
			Category: "Python Dasar", Difficulty: "LOTS", IsAlternative: true,
			QuestionText:  "[Soal Alternatif] Manakah deklarasi variabel di Python berikut ini yang SALAH dan akan menyebabkan SyntaxError?",
			OptionA:       "total_bayar = 50000", OptionB: "diskon2 = 0.1", OptionC: "_kode_barang = \"A01\"", OptionD: "total-bayar = 50000", OptionE: "statusAktif = True",
			CorrectOption: "D",
		},
		{
			Category: "Python Dasar", Difficulty: "MOTS", IsAlternative: true,
			Stimulus:      "skor = 100\nskor = skor + 50\nskor = skor - 20\nprint(skor)",
			QuestionText:  "[Soal Alternatif] Nilai akhir variabel skor yang dicetak di layar adalah ....",
			OptionA:       "80", OptionB: "100", OptionC: "120", OptionD: "150", OptionE: "130",
			CorrectOption: "E",
		},
		{
			Category: "Flowchart", Difficulty: "HOTS", IsAlternative: true,
			Stimulus:      "Pada flowchart kasir, kondisi Decision bertuliskan: total_belanja >= 100000. Cabang Ya diarahkan ke 'Tidak dapat diskon', sedangkan cabang Tidak diarahkan ke 'Dapat diskon 10%'.",
			QuestionText:  "[Soal Alternatif] Jika pelanggan berbelanja Rp150.000, hasil yang terjadi akibat kesalahan alur tersebut adalah ....",
			OptionA:       "Pelanggan mendapat diskon 10% sesuai aturan promosi", OptionB: "Pelanggan justru tidak mendapat diskon karena cabang Ya dan Tidak tertukar", OptionC: "Total belanja otomatis berubah menjadi Rp100.000", OptionD: "Flowchart berhenti pada simbol Input/Output sebelum mengecek harga", OptionE: "Diskon berubah menjadi 15% secara otomatis",
			CorrectOption: "B",
		},
		{
			Category: "Flowchart", Difficulty: "LOTS", IsAlternative: true,
			QuestionText:  "[Soal Alternatif] Pada pembuatan flowchart program kasir, langkah membaca input harga barang dan menampilkan struk total bayar sama-sama digambarkan menggunakan simbol ....",
			OptionA:       "Jajaran genjang (Input/Output)", OptionB: "Persegi panjang (Process)", OptionC: "Oval (Terminator)", OptionD: "Belah ketupat (Decision)", OptionE: "Lingkaran (Connector)",
			CorrectOption: "A",
		},
		{
			Category: "Literasi Digital", Difficulty: "HOTS", IsAlternative: true,
			QuestionText:  "[Soal Alternatif] Sebuah akun promosi membuat poster dengan teks kuning tipis di atas latar putih dan menggunakan foto produk milik toko lain tanpa izin. Dua pelanggaran yang dilakukan adalah ....",
			OptionA:       "Interaktivitas dan algoritma pencarian", OptionB: "Keterbacaan desain dan Hak atas Kekayaan Intelektual (HaKI)", OptionC: "Kecepatan jaringan dan ukuran RAM perangkat", OptionD: "Dekomposisi masalah dan abstraksi data", OptionE: "Enkripsi database dan pemrograman blok",
			CorrectOption: "B",
		},
		{
			Category: "Literasi Digital", Difficulty: "MOTS", IsAlternative: true,
			QuestionText:  "[Soal Alternatif] Kamu menerima video pesan berantai yang menampilkan tokoh terkenal mengumumkan pembagian kuota gratis lewat tautan mencurigakan. Tindakan membaca lateral (lateral reading) yang benar adalah ....",
			OptionA:       "Langsung mengklik tautan tersebut agar tidak kehabisan kuota", OptionB: "Meneruskan pesan ke grup kelas supaya teman ikut mengeklik", OptionC: "Menutup video lalu mengecek kebenarannya melalui situs berita resmi atau kanal verifikasi fakta", OptionD: "Menghitung jumlah tanda suka dan komentar pada video tersebut", OptionE: "Menyimpan video di galeri karena tampilannya tampak sangat nyata",
			CorrectOption: "C",
		},
	}
}
