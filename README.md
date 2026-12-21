# Aplikasi Kuis Edukasi Interaktif (Golang CLI)

Aplikasi kuis edukasi offline berbasis CLI yang ditulis dengan satu file `main.go` menggunakan library standar Go.

## Cara Menjalankan

Pastikan Go sudah terpasang, lalu jalankan perintah berikut di folder proyek:

```bash
go run main.go
```

Untuk menjalankan unit test:

```bash
go test -v
```

## Berkas Proyek

- `main.go` — Seluruh kode aplikasi (struktur data, baca/tulis JSON, logika kuis, sorting, searching, dan menu CLI).
- `soal.json` — Bank soal berisi 50 pertanyaan pengetahuan umum pilihan ganda (A-D) beserta penjelasannya.
- `pemain.json` — Dibuat otomatis saat aplikasi berjalan untuk menyimpan `username`, `skor_tertinggi`, dan `total_main`.
- `main_test.go` — Unit test untuk fungsi validasi, skor, pengacakan, sorting, searching, dan baca/tulis JSON.

## Fitur Utama

1. **Login Username**: Validasi 3-20 karakter (huruf, angka, underscore), tidak membedakan huruf besar/kecil.
2. **Mulai Main**: 15 soal acak tanpa duplikat (Fisher-Yates shuffle), validasi jawaban A-D, ringkasan skor & nilai, serta review jawaban salah.
3. **Leaderboard**: Peringkat pemain berdasarkan skor tertinggi menggunakan **Insertion Sort** (seri diurutkan A-Z).
4. **Cari Pemain**:
   - Sebagian username menggunakan **Linear Search**.
   - Username persis menggunakan **Binary Search** (data diurutkan A-Z terlebih dahulu dengan **Selection Sort**).
