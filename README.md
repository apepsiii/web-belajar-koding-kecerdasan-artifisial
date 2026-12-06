# Koding & AI Lab — Portal Belajar & Latihan Soal (Gin + SQLite)

Aplikasi web clean minimalis berbasis **Go (Gin)** dan **SQLite** untuk belajar materi ajar, latihan soal acak, try out, pelacakan progres siswa, serta manajemen soal oleh admin.

## Menjalankan Aplikasi

```powershell
cd C:\laragon\www\koding-learn
.\koding-learn.exe
```

Atau jalankan langsung dari source:
```powershell
go run .
```

Aplikasi berjalan secara default di `http://localhost:8080`:
- **Halaman Siswa:** `http://localhost:8080/`
- **Halaman Kisi-Kisi Siswa:** `http://localhost:8080/kisi-kisi`
- **Halaman Admin:** `http://localhost:8080/admin` (akses langsung lewat address bar)

## Kredensial Admin Default
- **Username:** `admin`
- **Password:** `niba2026`

*(Anda dapat mengatur kredensial awal sebelum inisialisasi pertama atau mengganti port/path database lewat environment variable `ADMIN_USER`, `ADMIN_PASS`, `PORT`, dan `DB_PATH`.)*

## Fitur Utama
- **Siswa:** Masuk dengan nama & kelas (`X PM`, `X MPLB`, `XI PM`, `XI MPLB`, `XII PM`, `XII MPLB`), membaca 5 bab materi ajar + menandai progres selesai, latihan soal acak per topik + filter soal alternatif, simulasi Try Out ber-timer, serta riwayat nilai.
- **Privasi Kunci Jawaban:** Setelah submit latihan/tryout, siswa hanya melihat **Nilai Akhir** dan status **Benar / Salah** per soal (kunci jawaban benar tidak ditampilkan).
- **Bank Soal Prebuilt:** Tersedia **50 soal acak** (40 soal inti + 10 soal alternatif variasi) di SQLite (`data/koding.db`).
- **Admin:** Login admin terproteksi cookie sesi, CRUD bank soal & materi ajar, serta rekap progres belajar dan nilai seluruh siswa per kelas.
