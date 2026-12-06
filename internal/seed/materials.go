package seed

import "koding-learn/internal/models"

func defaultMaterials() []models.Material {
	return []models.Material{
		{
			Slug:         "bab-1-computational-thinking",
			ChapterOrder: 1,
			Category:     "Computational Thinking",
			Title:        "Bab 1: Berpikir Komputasional (Cara Mikir Terstruktur ala Programmer)",
			Summary:      "Belajar memecah masalah rumit jadi langkah sederhana memakai 4 pilar Computational Thinking dengan contoh kehidupan sehari-hari.",
			ContentHTML: `
<div class="callout">
  <strong>Inti Bab Ini:</strong> Berpikir Komputasional <em>bukan</em> berarti kamu harus berpikir seperti robot, melainkan cara menyusun masalah besar agar rapi, logis, dan mudah diselesaikan oleh manusia maupun komputer.
</div>

<h3>Analogi Sederhana: Menyiapkan Acara Pentas Seni Sekolah</h3>
<p>Bayangkan kamu ditunjuk menjadi ketua panitia Pentas Seni. Kalau dipikirkan sekaligus, pasti terasa pusing dan berat. Supaya beres tanpa panik, secara alami kamu akan membagi tugas, mencari pola acara tahun lalu, fokus pada hal penting saja, lalu membuat jadwal urutannya. Itulah sebenarnya <strong>4 Pilar Berpikir Komputasional</strong>!</p>

<h3>4 Pilar Berpikir Komputasional</h3>
<table>
  <thead>
    <tr>
      <th>Pilar</th>
      <th>Artinya dengan Bahasa Sederhana</th>
      <th>Contoh Sehari-hari &amp; Kasus Soal</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>1. Dekomposisi</strong><br/><em>(Decomposition)</em></td>
      <td><strong>Memecah masalah besar</strong> menjadi bagian-bagian kecil agar mudah dikerjakan satu per satu.</td>
      <td>Membuat aplikasi kantin dipecah menjadi bagian daftar menu, keranjang, kasir, dan laporan stok.</td>
    </tr>
    <tr>
      <td><strong>2. Pengenalan Pola</strong><br/><em>(Pattern Recognition)</em></td>
      <td><strong>Mencari kesamaan atau kebiasaan berulang</strong> dari data/kejadian sebelumnya.</td>
      <td>Melihat catatan toko sekolah: pengiriman selalu terlambat tiap mendekati hari libur nasional, atau es teh selalu laku jam istirahat.</td>
    </tr>
    <tr>
      <td><strong>3. Abstraksi</strong><br/><em>(Abstraction)</em></td>
      <td><strong>Ambil intinya saja</strong>, buang detail yang tidak penting.</td>
      <td>Saat menggambar denah evakuasi kebakaran, yang ditampilkan cukup pintu darurat, tangga, dan titik kumpul (warna cat tembok diabaikan).</td>
    </tr>
    <tr>
      <td><strong>4. Algoritma</strong><br/><em>(Algorithm Design)</em></td>
      <td><strong>Menyusun langkah berurutan yang jelas</strong> dari awal sampai selesai.</td>
      <td>Resep memasak mie instan langkah 1–4, atau alur kasir dari hitung total sampai cetak struk.</td>
    </tr>
  </tbody>
</table>

<h3>Istilah Penting Lain yang Sering Muncul di Ujian</h3>
<ul>
  <li><strong>Model:</strong> Gambaran sederhana dari persoalan nyata sebelum dibuat program sungguhan (seperti maket gedung sebelum rumah dibangun).</li>
  <li><strong>Pseudocode:</strong> Cara menuliskan langkah algoritma dengan bahasa manusia yang terstruktur (belum pakai kode Python/C++ asli), misalnya: <code>Jika nilai &gt;= 75 maka Tampilkan "Lulus"</code>.</li>
  <li><strong>Moda <em>Unplugged</em> vs <em>Plugged</em>:</strong> Belajar logika koding <em>tanpa</em> komputer (pakai kartu atau papan tulis) disebut <strong>Unplugged</strong>, sedangkan memakai komputer/laptop disebut <strong>Plugged</strong>.</li>
</ul>

<div class="callout callout-tip">
  <strong>Ingat Cepat:</strong><br/>
  • Pecah masalah = <strong>Dekomposisi</strong><br/>
  • Cari kebiasaan/tren sama = <strong>Pengenalan Pola</strong><br/>
  • Ambil inti, buang detail sepele = <strong>Abstraksi</strong><br/>
  • Urutan langkah logis = <strong>Algoritma</strong>
</div>`,
		},
		{
			Slug:         "bab-2-python-variabel-tipe-data-aritmetika",
			ChapterOrder: 2,
			Category:     "Python Dasar",
			Title:        "Bab 2: Variabel, Tipe Data, dan Hitung-Hitungan di Python",
			Summary:      "Panduan santai memahami cara Python menyimpan data, aturan nama variabel, operasi matematika, serta kenapa angka + huruf bisa bikin error.",
			ContentHTML: `
<div class="callout">
  <strong>Inti Bab Ini:</strong> Di Python, kita menyimpan data ke dalam "kotak berlabel" bernama <strong>variabel</strong>. Setiap isi kotak punya <strong>tipe data</strong> sendiri supaya komputer tahu cara mengolahnya.
</div>

<h3>1. Variabel = Kotak Penyimpanan Berlabel</h3>
<p>Bayangkan kamu punya kotak bertuliskan <code>uang_saku</code> berisi <code>20000</code>. Di Python, menulisnya semudah:</p>
<pre><code>uang_saku = 20000
uang_saku = uang_saku - 5000   # Isinya berubah jadi 15000!
print(uang_saku)               # Menampilkan: 15000</code></pre>

<div class="callout callout-warn">
  <strong>Aturan Wajib Nama Variabel (Sering Keluar di Soal!):</strong><br/>
  • <strong>BOLEH:</strong> huruf, angka (asal bukan di depan), dan garis bawah <code>_</code>. Contoh benar: <code>nilai_siswa</code>, <code>_kode</code>, <code>nilai2</code>.<br/>
  • <strong>DILARANG (Error):</strong> diawali angka (<code>1nilai</code>), pakai spasi (<code>nilai siswa</code>), pakai tanda kurang/strip (<code>total-bayar</code>), atau memakai kata perintah Python seperti <code>class</code>, <code>if</code>, <code>for</code>.
</div>

<h3>2. Empat Tipe Data Dasar yang Wajib Hafal</h3>
<table>
  <thead>
    <tr>
      <th>Tipe Data</th>
      <th>Artinya</th>
      <th>Contoh Penulisan</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>int</code> (Integer)</td>
      <td>Bilangan bulat (tanpa koma)</td>
      <td><code>umur = 16</code>, <code>jumlah = 4</code></td>
    </tr>
    <tr>
      <td><code>float</code></td>
      <td>Bilangan desimal (pakai titik <code>.</code>)</td>
      <td><code>berat = 52.5</code>, <code>diskon = 0.1</code></td>
    </tr>
    <tr>
      <td><code>str</code> (String)</td>
      <td>Teks atau karakter (diapit kutip <code>"..."</code> atau <code>'...'</code>)</td>
      <td><code>nama = "Sinta"</code>, <code>huruf = 'A'</code></td>
    </tr>
    <tr>
      <td><code>bool</code> (Boolean)</td>
      <td>Nilai benar/salah hanya dua pilihan</td>
      <td><code>lulus = True</code>, <code>aktif = False</code></td>
    </tr>
  </tbody>
</table>

<h3>3. Operasi Aritmetika &amp; Urutan Pengerjaan</h3>
<p>Sama seperti matematika sekolah, tanda kurung <code>(...)</code> dikerjakan paling dulu, lalu kali <code>*</code> / bagi <code>/</code> / sisa bagi <code>%</code>, baru tambah <code>+</code> dan kurang <code>-</code>.</p>
<pre><code>hasil_1 = 10 + 4 * 2      # 4 * 2 dikerjakan dulu (=8), lalu 10 + 8 = 18
hasil_2 = (10 + 4) * 2    # (10 + 4) dulu (=14), lalu 14 * 2 = 28
sisa = 17 % 5             # Modulo (%) mencari SISA bagi: 17 dibagi 5 = 3 sisa 2 -> hasilnya 2</code></pre>

<h3>4. Jebakan Terbesar Pemula: Angka + Teks = TypeError!</h3>
<p>Apa yang terjadi jika kita menjumlahkan angka (<code>int</code>) dengan huruf/teks (<code>str</code>)?</p>
<pre><code>angka = 10
huruf = 'A'
hasil = angka + huruf     # ERROR (TypeError)! Python bingung menjumlahkan angka dengan huruf.</code></pre>
<p><strong>Cara Memperbaikinya (Type Casting):</strong></p>
<ul>
  <li>Kalau ingin <strong>menjumlahkan secara matematika</strong> (misal <code>a = "10"</code> dan <code>b = 5</code>): ubah teks jadi angka pakai <code>int(a) + b</code> → hasilnya <code>15</code>.</li>
  <li>Kalau ingin <strong>menggabungkan jadi teks</strong> (misal <code>stok = 25</code> dan <code>satuan = 'pcs'</code>): ubah angka jadi teks pakai <code>str(stok) + satuan</code> → hasilnya <code>"25pcs"</code>.</li>
</ul>`,
		},
		{
			Slug:         "bab-3-flowchart",
			ChapterOrder: 3,
			Category:     "Flowchart",
			Title:        "Bab 3: Membaca & Membuat Flowchart Tanpa Bingung",
			Summary:      "Mengenal 5 simbol flowchart dengan bentuk yang mudah diingat, cara menyusun alurnya, dan trik menghindari logika Ya/Tidak yang tertukar.",
			ContentHTML: `
<div class="callout">
  <strong>Inti Bab Ini:</strong> Flowchart (diagram alir) adalah gambar peta jalan sebuah program. Sebelum menulis kode panjang, programmer menggambar alurnya pakai bentuk-bentuk standar agar siapa pun langsung paham.
</div>

<h3>5 Simbol Dasar Flowchart yang Wajib Dikenali</h3>
<table>
  <thead>
    <tr>
      <th>Nama Simbol</th>
      <th>Bentuknya</th>
      <th>Kegunaan Sederhana</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>Terminator</strong></td>
      <td>Oval / Kapsul</td>
      <td>Pintu masuk dan keluar program (<strong>Mulai</strong> dan <strong>Selesai</strong>).</td>
    </tr>
    <tr>
      <td><strong>Input / Output</strong></td>
      <td>Jajaran Genjang</td>
      <td>Menerima masukan (misal <em>Input panjang</em>) atau menampilkan hasil ke layar (<em>Tampilkan luas</em>).</td>
    </tr>
    <tr>
      <td><strong>Process</strong></td>
      <td>Persegi Panjang</td>
      <td>Melakukan perhitungan atau pekerjaan (misal <code>luas = panjang * lebar</code>).</td>
    </tr>
    <tr>
      <td><strong>Decision</strong></td>
      <td>Belah Ketupat <em>(Diamond)</em></td>
      <td>Persimpangan pilihan kondisi <strong>Ya</strong> atau <strong>Tidak</strong> (misal <code>nilai &gt;= 75?</code>).</td>
    </tr>
    <tr>
      <td><strong>Flowline</strong></td>
      <td>Garis Panah</td>
      <td>Penunjuk arah urutan langkah berikutnya.</td>
    </tr>
  </tbody>
</table>

<h3>Contoh Alur Lengkap: Menghitung Luas Persegi Panjang</h3>
<p>Bayangkan alur kerja kalkulator sederhana:</p>
<ol>
  <li><strong>Mulai</strong> <em>(Oval)</em></li>
  <li><strong>Input</strong> panjang &amp; lebar <em>(Jajaran Genjang)</em></li>
  <li><strong>Hitung</strong> <code>luas = panjang * lebar</code> <em>(Persegi Panjang)</em></li>
  <li><strong>Tampilkan</strong> hasil luas <em>(Jajaran Genjang)</em></li>
  <li><strong>Selesai</strong> <em>(Oval)</em></li>
</ol>

<div class="callout callout-warn">
  <strong>Waspada Jebakan Logika Decision!</strong><br/>
  Pada simbol belah ketupat <code>nilai &gt;= 75</code>, selalu cek ke mana panah <strong>Ya</strong> dan panah <strong>Tidak</strong> mengarah.<br/>
  Jika nilai siswa <code>82</code> (artinya <code>82 &gt;= 75</code> bernilai <strong>Ya</strong>), tetapi cabang <strong>Ya</strong> salah disambung ke tulisan <em>"Tidak Lulus"</em>, maka siswa pintar justru dinyatakan gagal! Solusinya: tukar arah label cabang <strong>Ya</strong> dan <strong>Tidak</strong>.
</div>`,
		},
		{
			Slug:         "bab-4-literasi-digital-multimedia",
			ChapterOrder: 4,
			Category:     "Literasi Digital",
			Title:        "Bab 4: Literasi Digital, Desain Konten Menarik & Anti-Hoaks",
			Summary:      "Cara membuat konten digital yang enak dibaca, memilih jenis konten yang pas, menghormati hak cipta (HaKI), dan mengecek hoaks/deepfake.",
			ContentHTML: `
<div class="callout">
  <strong>Inti Bab Ini:</strong> Literasi digital bukan sekadar bisa main HP atau media sosial, tetapi mampu menggunakan teknologi secara <strong>cerdas, kreatif, aman, dan beretika</strong> (gabungan pengetahuan, keterampilan, dan sikap).
</div>

<h3>1. Memilih Jenis Konten yang Tepat</h3>
<ul>
  <li><strong>Teks</strong> (artikel, caption): cocok untuk detail tertulis, tetapi cepat bikin bosan jika terlalu panjang tanpa gambar.</li>
  <li><strong>Gambar / Infografis:</strong> juara untuk merangkum data/angka supaya cepat dipahami sekali lihat.</li>
  <li><strong>Audio / Podcast:</strong> cocok didengarkan sambil beraktivitas tanpa menatap layar.</li>
  <li><strong>Video / Screencast:</strong> paling efektif untuk tutorial langkah demi langkah (tampil layar + suara penjelasan sekaligus).</li>
  <li><strong>Konten Interaktif</strong> (kuis, simulasi, microsite): membuat audiens ikut klik dan memilih langsung, cocok untuk promosi kreatif.</li>
</ul>

<h3>2. Empat Prinsip Desain Konten Berkualitas</h3>
<table>
  <thead>
    <tr>
      <th>Prinsip</th>
      <th>Artinya</th>
      <th>Contoh Salah vs Benar</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>Keterbacaan</strong></td>
      <td>Tulisan mudah dibaca tanpa memicingkan mata.</td>
      <td><em>Salah:</em> teks kuning di latar putih.<br/><em>Benar:</em> teks gelap di latar terang yang kontras.</td>
    </tr>
    <tr>
      <td><strong>Estetika</strong></td>
      <td>Tata letak rapi, warna serasi, font tidak berlebihan.</td>
      <td><em>Salah:</em> 5 jenis font dekoratif acak.<br/><em>Benar:</em> maksimal 2 jenis font yang rapi.</td>
    </tr>
    <tr>
      <td><strong>Keterjangkauan</strong></td>
      <td>Bisa diakses beragam pengguna (termasuk disabilitas &amp; HP standar).</td>
      <td>Sertakan teks jelas/subtitle agar semua orang tetap paham.</td>
    </tr>
    <tr>
      <td><strong>Interaktivitas</strong></td>
      <td>Ada ajakan atau fitur yang melibatkan audiens.</td>
      <td>Menambahkan tombol, QR Code, tautan klik, atau kuis.</td>
    </tr>
  </tbody>
</table>

<h3>3. Etika HaKI, Bahaya Deepfake &amp; Teknik Membaca Lateral</h3>
<ul>
  <li><strong>Hormati HaKI (Hak atas Kekayaan Intelektual):</strong> Jangan pernah menghapus <em>watermark</em> foto orang lain atau memakai musik berhak cipta tanpa izin. Selalu pakai aset bebas lisensi dan cantumkan sumber rujukan!</li>
  <li><strong>Waspada Deepfake:</strong> Video atau rekaman suara palsu buatan AI yang tampak sangat nyata seolah tokoh terkenal mengucapkan sesuatu yang tidak pernah ia katakan.</li>
  <li><strong>Membaca Lateral (Lateral Reading):</strong> Saat dapat berita heboh atau video viral, <strong>jangan langsung share!</strong> Buka tab baru, cek siapa pembuatnya, cari bukti fakta, dan bandingkan dengan media berita tepercaya lainnya.</li>
</ul>`,
		},
		{
			Slug:         "bab-5-konten-kreator-dan-model-ai",
			ChapterOrder: 5,
			Category:     "Pengayaan AI & Konten",
			Title:        "Bab 5 (Pengayaan): Konten Kreator & Cara Kerja Model AI",
			Summary:      "Pengenalan langkah ideation & storytelling konten kreator, bedanya Open vs Closed Model AI, AI Provider, Fine-Tuning, dan AI Multimodal.",
			ContentHTML: `
<div class="callout">
  <strong>Inti Bab Ini:</strong> Kamu akan memahami bagaimana kreator merancang konten yang memikat audiens sekaligus mengenal istilah-istilah penting di balik teknologi Kecerdasan Artifisial (AI) modern.
</div>

<h3>1. Alur Sukses Konten Kreator</h3>
<ul>
  <li><strong>Ideation (Mencari Ide):</strong> Tahap menggali dan menyaring topik yang benar-benar dicari audiens, bukan asal posting.</li>
  <li><strong>Storytelling (Bercerita):</strong> Menyusun pesan seperti cerita: mulai dari <strong>Hook</strong> (kalimat/visual pemikat 3 detik pertama) → <strong>Konflik/Cerita</strong> → <strong>Solusi</strong> → <strong>CTA</strong> (ajakan bertindak seperti klik link/ikuti akun).</li>
  <li><strong>Pilih Platform yang Pas:</strong> Video vertikal singkat cocok untuk TikTok/Instagram Reels; tutorial panjang cocok untuk YouTube; konten karier &amp; bisnis cocok untuk LinkedIn.</li>
</ul>

<h3>2. Mengenal Model AI dengan Analogi Mudah</h3>
<ul>
  <li><strong>Model AI:</strong> "Otak" program yang sudah dilatih membaca jutaan data agar bisa menebak pola, menjawab pertanyaan, atau membuat prediksi.</li>
  <li><strong>Open Model vs Closed Model:</strong>
    <br/>• <strong>Open Model</strong> (contoh: Llama, Gemma, Mistral): Resep dan bobotnya dibuka ke umum, bisa diunduh dan dipasang di komputer/server milik sendiri. Cocok kalau data sangat rahasia (misalnya rekam medis rumah sakit).
    <br/>• <strong>Closed Model</strong> (contoh: Gemini, GPT, Claude): Dikelola penuh oleh perusahaan penyedianya, kita tinggal pakai lewat web atau API tanpa repot beli server GPU mahal.
  </li>
  <li><strong>AI Provider &amp; API Key:</strong> <em>AI Provider</em> adalah penyedia layanan AI (Google AI, OpenAI, Anthropic, Hugging Face), sedangkan <code>API Key</code> adalah "kunci akses rahasia" agar aplikasi kita bisa terhubung ke server mereka.</li>
  <li><strong>Fine-Tuning vs Prompting:</strong> <em>Prompting</em> itu seperti memberi instruksi sesaat lewat chat; sedangkan <strong>Fine-Tuning</strong> adalah melatih ulang model dengan data khusus perusahaan/bidang tertentu supaya jawabannya konsisten memakai istilah bidang tersebut.</li>
  <li><strong>AI Multimodal:</strong> AI yang tidak cuma paham teks, tapi bisa mengolah gabungan <strong>teks + gambar + suara + video</strong> sekaligus (misalnya kamu memfoto mesin rusak dan merekam suaranya, lalu AI menjelaskan cara perbaikannya).</li>
</ul>

<div class="callout callout-tip">
  <strong>Prinsip Human-Centered AI:</strong> AI adalah alat bantu manusia, bukan pengganti akal sehat. Untuk keputusan penting (kesehatan, hukum, nilai siswa), manusia tetap wajib memeriksa dan bertanggung jawab!
</div>`,
		},
	}
}
