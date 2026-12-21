# PRD: Aplikasi Kuis Edukasi Interaktif

*Product Requirements Document, versi 2.2 (offline, satu file, array statis, JSON), Tugas Besar Kuliah (Golang)*

## 1. Ringkasan

Aplikasi kuis edukasi **offline** berbasis **CLI**, ditulis dalam **satu file `main.go`** hanya dengan **library standar Go**, dengan data tersimpan di **file JSON**. Pemain memasukkan username, lalu memilih menu: **Mulai Main**, **Leaderboard**, atau **Cari Pemain**. Setiap game berisi **15 soal acak** (pilihan A-D) dari bank soal umum berisi 50-100 soal. Hasil game menampilkan jumlah benar, salah, skor, dan skor tertinggi pemain. Aplikasi memuat **prosedur, fungsi, tipe bentukan & array statis, pencarian nilai ekstrim (maksimum/minimum), sorting (insertion dan selection sort), dan searching (linear dan binary search)**.

## 2. Tujuan dan Batasan

| Batasan | Keputusan |
| --- | --- |
| Mode | Offline, satu komputer, tanpa server dan tanpa jaringan |
| Kode | Satu file `main.go` (ditambah `go.mod`) |
| Library | Hanya library standar: `fmt`, `bufio`, `os`, `strings`, `encoding/json`, `math/rand` |
| Penyimpanan | Dua file JSON: `soal.json` (bank soal) dan `pemain.json` (data pemain) |
| Antarmuka | CLI polos, tanpa library tampilan |
| Syarat tugas | Prosedur, fungsi, tipe bentukan, array, nilai ekstrim (max/min), sorting, searching |
| Kompleksitas | Sederhana: fokus pada kode yang rapi dan bisa dijelaskan |

**Tujuan:** menghasilkan kuis yang berjalan stabil, soalnya berbeda tiap main, skor tertinggi tersimpan per username, dan setiap syarat tugas bisa ditunjuk langsung di kode.

## 3. Ruang Lingkup

| Masuk lingkup | Di luar lingkup |
| --- | --- |
| Login berbasis username (tanpa password) | Server, jaringan, multiplayer |
| 15 soal acak per game dari `soal.json` | Mode admin dan antarmuka tambah soal |
| Validasi input jawaban A-D | Timer dan bonus kecepatan (lihat bagian 15) |
| Hasil: benar, salah, skor, skor tertinggi | Tampilan berwarna atau TUI |
| Leaderboard terurut (insertion sort) | Website atau aplikasi mobile |
| Cari Pemain (linear dan binary search) | Akun dengan password |
| Review jawaban salah dengan penjelasan | Database SQL |

## 4. Kebutuhan Fungsional

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| FR-01 | Pemain memasukkan username (3-20 karakter, huruf/angka/underscore). Input tidak valid meminta ulang. | Wajib |
| FR-02 | Username baru ditambahkan ke `pemain.json`; username lama memakai data yang ada. Username tidak membedakan huruf besar/kecil. | Wajib |
| FR-03 | Menu utama: 1. Mulai Main, 2. Leaderboard, 3. Cari Pemain, 4. Keluar. Input menu tidak valid meminta ulang. | Wajib |
| FR-04 | Setiap game memilih tepat 15 soal acak dari bank soal, tanpa duplikat dalam satu game. | Wajib |
| FR-05 | Soal tampil satu per satu dengan nomor (misalnya 3/15) dan opsi A-D. | Wajib |
| FR-06 | Jawaban selain A-D (termasuk kosong atau lebih dari satu huruf) ditolak dan diminta ulang. Huruf kecil diterima. | Wajib |
| FR-07 | Setelah soal ke-15, tampil jumlah benar, jumlah salah, skor, dan skor tertinggi pemain. | Wajib |
| FR-08 | Skor tertinggi hanya berubah jika skor game baru lebih besar (90 lalu 80 tetap 90). | Wajib |
| FR-09 | Leaderboard menampilkan semua pemain yang pernah main, diurutkan dari skor tertinggi memakai **insertion sort**. Skor sama diurutkan menurut username A-Z, disertai ringkasan pemain dengan skor tertinggi (maksimum) dan terendah (minimum). | Wajib |
| FR-10 | Cari Pemain punya dua mode: (a) **linear search** untuk sebagian username, (b) **binary search** untuk username persis pada data yang diurutkan A-Z dengan **selection sort**. | Wajib |
| FR-11 | Review: setelah game, pemain dapat melihat soal yang salah, jawabannya, jawaban benar, dan penjelasan. | Sebaiknya |
| FR-12 | Aplikasi memuat soal dari `soal.json`. Jika file tidak ada atau rusak, tampil pesan jelas lalu program berhenti dengan rapi. | Wajib |
| FR-13 | `pemain.json` dibuat otomatis jika belum ada, dan ditulis ulang setiap kali skor tertinggi berubah. | Wajib |

## 5. Pemenuhan Syarat Tugas

| Syarat | Implementasi | Letak di kode |
| --- | --- | --- |
| **Prosedur** (tanpa nilai kembali) | Semua fungsi tampilan, pengurutan, dan alur permainan | `tampilkanMenu`, `tampilkanSoal`, `tampilkanHasil`, `tampilkanLeaderboard`, `tampilkanReview`, `urutkanSkorInsertion`, `urutkanNamaSelection`, `mainkanGame`, `menuCariPemain` |
| **Fungsi** (dengan nilai kembali) | Validasi, hitung skor, acak soal, pencarian, nilai ekstrim, baca/tulis JSON | `validasiJawaban`, `validasiUsername`, `hitungSkor`, `acakSoal`, `muatSoal`, `muatPemain`, `cariIndeksSkorMax`, `cariIndeksSkorMin` |
| **Tipe bentukan & Array statis** | Struktur data dan array kapasitas tetap `NMAX = 100` | `Soal`, `Pemain`, `JawabanSalah`, `tabSoal`, `tabPemain`, `tabJawabanSalah` |
| **Nilai Ekstrim (Max/Min)** | Mencari indeks pemain dengan skor tertinggi dan terendah pada array | `cariIndeksSkorMax`, `cariIndeksSkorMin` |
| **Sorting 1: insertion sort** | Mengurutkan leaderboard berdasarkan skor tertinggi (turun) | `urutkanSkorInsertion` |
| **Sorting 2: selection sort** | Mengurutkan pemain berdasarkan username A-Z, sebagai syarat binary search | `urutkanNamaSelection` |
| **Searching 1: linear search** | Mencari pemain yang username-nya memuat kata kunci | `cariPemainLinear` |
| **Searching 2: binary search** | Mencari username persis pada array yang sudah terurut A-Z | `cariPemainBinary` |
| **Pengacakan** | Fisher-Yates shuffle pada array soal, lalu ambil 15 pertama | `acakSoal` |

Semua sorting, searching, dan pencarian nilai ekstrim dikerjakan pada array statis di memori yang dimuat dari JSON, sehingga algoritmanya terlihat jelas di kode. Sorting ditulis sendiri, tidak memakai paket `sort`.

## 6. Aturan Skor

```
skor  = jumlah_benar x 10          (maksimal 15 x 10 = 150)
nilai = jumlah_benar / 15 x 100    (ditampilkan sebagai info tambahan)
```

- Skor tertinggi disimpan per username di `pemain.json`.
- Aturan pembaruan: `if skorBaru > skorTertinggi { simpan }`.
- Semua perhitungan memakai integer. Nilai 0-100 dibulatkan ke bawah.
- `hitungSkor(benar int) int` dibuat murni agar mudah diuji.

## 7. Alur Pengguna

1. Program dibuka, `soal.json` dan `pemain.json` dimuat ke slice.
2. Pemain memasukkan username.
3. Menu utama muncul dan berulang sampai pemain memilih Keluar.
4. **Mulai Main:** 15 soal acak tampil bergantian, pemain mengetik A-D, lalu hasil muncul dan skor tertinggi diperbarui serta disimpan.
5. Setelah hasil, pemain boleh membuka review jawaban salah atau kembali ke menu.
6. **Leaderboard:** pemain diurutkan dengan insertion sort lalu ditampilkan.
7. **Cari Pemain:** pilih mode linear (sebagian nama) atau binary (nama persis).

**Contoh tampilan soal:**

```
==============================
 Soal 3/15
------------------------------
 Apa ibu kota Australia?

  A. Sydney
  B. Canberra
  C. Melbourne
  D. Perth
==============================
Jawabanmu (A-D): _
```

**Contoh hasil:**

```
Benar : 12    Salah : 3
Skor  : 120   Nilai : 80
Skor tertinggimu: 130
```

## 8. Penyimpanan Data (JSON)

Bank soal dibuat sendiri dan disertakan di folder program. Data pemain dibuat otomatis. Keduanya dibaca ke slice saat program mulai.

**`soal.json`**

```json
[
  {
    "id": 1,
    "teks": "Apa ibu kota Australia?",
    "opsi": ["Sydney", "Canberra", "Melbourne", "Perth"],
    "jawaban": "B",
    "penjelasan": "Canberra adalah ibu kota, bukan Sydney."
  }
]
```

**`pemain.json`**

```json
[
  { "username": "andi", "skor_tertinggi": 130, "total_main": 4 },
  { "username": "budi", "skor_tertinggi": 90, "total_main": 2 }
]
```

| Entitas | Atribut | Catatan |
| --- | --- | --- |
| Soal | id, teks, opsi (4 pilihan), jawaban (A-D), penjelasan | Dibaca saja oleh aplikasi |
| Pemain | username (unik, huruf kecil), skor\_tertinggi, total\_main | Ditulis ulang setelah skor berubah |

Penyimpanan memakai `os.ReadFile`, `os.WriteFile`, `json.Unmarshal`, dan `json.MarshalIndent`. File `pemain.json` dikecualikan dari Git.

## 9. Rancangan Kode (satu file)

Semua kode berada di `main.go`, dikelompokkan dengan komentar pembatas.

```go
// ===== TIPE DATA =====
type Soal struct {
    ID         int       `json:"id"`
    Teks       string    `json:"teks"`
    Opsi       [4]string `json:"opsi"`
    Jawaban    string    `json:"jawaban"` // "A".."D"
    Penjelasan string    `json:"penjelasan"`
}

type Pemain struct {
    Username      string `json:"username"`
    SkorTertinggi int    `json:"skor_tertinggi"`
    TotalMain     int    `json:"total_main"`
}

type JawabanSalah struct {
    Soal        Soal
    JawabanUser string
}

type tabSoal [NMAX]Soal
type tabPemain [NMAX]Pemain
type tabJawabanSalah [NMAX]JawabanSalah

// ===== DATA JSON =====
func muatSoal(path string) (tabSoal, int, error)
func muatPemain(path string) (tabPemain, int, error)
func simpanPemain(path string, T tabPemain, n int) error
func ambilAtauBuatPemain(T *tabPemain, n *int, username string) int

// ===== LOGIKA =====
func validasiUsername(s string) bool
func validasiJawaban(input string) (string, bool)
func acakSoal(semua tabSoal, nTotal int, jumlah int) (tabSoal, int) // Fisher-Yates
func hitungSkor(benar int) int
func perbaruiSkorTertinggi(p *Pemain, skorBaru int) bool // true jika rekor baru

// ===== SORTING =====
func urutkanSkorInsertion(T *tabPemain, n int) // skor turun, seri: username A-Z
func urutkanNamaSelection(T *tabPemain, n int) // username A-Z

// ===== NILAI EKSTRIM =====
func cariIndeksSkorMax(T tabPemain, n int) int // -1 jika kosong
func cariIndeksSkorMin(T tabPemain, n int) int // -1 jika kosong

// ===== SEARCHING =====
func cariPemainLinear(T tabPemain, n int, kata string) (tabPemain, int)
func cariPemainBinary(T tabPemain, n int, nama string) int // -1 jika tidak ada

// ===== TAMPILAN =====
func tampilkanMenu()
func tampilkanSoal(s Soal, no, total int)
func tampilkanHasil(benar, salah, skor, tertinggi int)
func tampilkanLeaderboard(T tabPemain, n int)
func tampilkanReview(T tabJawabanSalah, n int)

// ===== ALUR UTAMA =====
func mainkanGame(daftarSoal tabSoal, nSoal int, p *Pemain, reader *bufio.Reader)
func menuCariPemain(T tabPemain, n int, reader *bufio.Reader)
func main()
```

Aturan penulisan: satu fungsi satu tugas, input dibaca lewat `bufio.Reader` dan dirapikan dengan `strings.TrimSpace`, error dikembalikan ke pemanggil lalu ditampilkan di `main`. `cariPemainBinary` hanya dipanggil pada array yang sudah diurutkan dengan `urutkanNamaSelection`. Karena `tabPemain` dikirim *by value* ke `tampilkanLeaderboard` dan `menuCariPemain`, pengurutan di dalamnya tidak mengubah urutan array asli di `main`.

## 10. Laporan yang Diserahkan

| Item | Isi |
| --- | --- |
| Kode | `main.go`, `go.mod`, `soal.json` |
| Flowchart | Alur utama program (login, menu, keluar) dan alur `mainkanGame` (15 soal, validasi, hasil) |
| ERD / diagram data | Dua entitas, Soal dan Pemain, beserta atributnya. Karena data berupa JSON, keduanya tidak punya relasi kunci asing; gambarkan sebagai diagram struktur data |
| Penjelasan algoritma | Insertion sort, selection sort, linear search, binary search, dan Fisher-Yates, masing-masing dengan lokasi fungsinya |
| Bukti uji | Tangkapan layar: main, leaderboard, pencarian, input salah |
| README | Cara menjalankan: `go run main.go` |

## 11. Pengujian

Pengujian utama dilakukan manual. Jika waktu cukup, tambahkan `main_test.go` untuk fungsi murni (kode aplikasi tetap satu file `main.go`).

| Area | Kasus uji |
| --- | --- |
| `validasiJawaban` | `a`, `B`, `E`, kosong, `AB`, spasi |
| `validasiUsername` | terlalu pendek, terlalu panjang, simbol, valid |
| `hitungSkor` | 0 benar, 15 benar, campuran |
| `acakSoal` | hasil tepat 15, tanpa duplikat, aman bila soal kurang dari 15 |
| `urutkanSkorInsertion` | skor berbeda, skor sama, satu pemain, daftar kosong |
| `urutkanNamaSelection` | huruf campuran, nama sama awalan, satu pemain |
| `cariPemainLinear` | kata sebagian, huruf besar/kecil, tidak ketemu |
| `cariPemainBinary` | elemen pertama, tengah, terakhir, tidak ada, daftar kosong |
| `cariIndeksSkorMax` / `Min` | daftar kosong (-1), beberapa pemain dengan skor berbeda |
| Skor tertinggi | 90 lalu 80 tetap 90; 70 lalu 95 jadi 95 |
| File JSON | `pemain.json` belum ada, `soal.json` hilang, file rusak |
| Alur manual | Main dua kali dengan username sama, soal berbeda; tutup program, buka lagi, skor tetap ada |

## 12. Rencana Pengerjaan

| Tahap | Pekerjaan | Hasil |
| --- | --- | --- |
| 1 | Tulis `soal.json` (mulai 20-30 soal), fungsi `muatSoal`, `muatPemain`, `simpanPemain` | Data bisa dibaca dan ditulis |
| 2 | Login, `validasiUsername`, `validasiJawaban`, `acakSoal`, `hitungSkor` | Logika inti |
| 3 | `mainkanGame`, `tampilkanSoal`, `tampilkanHasil` | Game bisa dimainkan |
| 4 | `perbaruiSkorTertinggi`, `urutkanSkorInsertion`, leaderboard | Skor tertinggi dan peringkat |
| 5 | `urutkanNamaSelection`, `cariPemainLinear`, `cariPemainBinary`, menu Cari Pemain | Sorting kedua dan searching |
| 6 | Review jawaban salah, tambah soal hingga 50+ | Fitur edukasi |
| 7 | Uji manual, flowchart, diagram data, README, laporan | Siap dikumpulkan |

Setiap tahap menghasilkan program yang bisa dijalankan, jadi versi terakhir yang stabil selalu bisa dikumpulkan.

## 13. Risiko dan Mitigasi

| Risiko | Mitigasi |
| --- | --- |
| `pemain.json` rusak jika program tertutup saat menulis | Tulis ke file sementara lalu `os.Rename`; tangani error baca dengan pesan jelas |
| Satu file menjadi panjang dan sulit dibaca | Komentar pembatas per bagian, urutan sesuai bagian 9 |
| Menulis 50-100 soal beserta penjelasan memakan waktu | Mulai dari 30 soal, tambah bertahap |
| Binary search salah karena data belum terurut | Selalu panggil `urutkanNamaSelection` pada salinan sebelum `cariPemainBinary` |
| Sorting mengubah urutan data asli | Urutkan salinan slice, bukan slice utama |
| Input pengguna merusak alur (baris kosong, spasi) | `bufio.Reader`, `strings.TrimSpace`, validasi di fungsi terpisah |

## 14. Kriteria Penerimaan

- [ ] Program berjalan dari satu file `main.go` hanya dengan library standar.
- [ ] `pemain.json` dibuat otomatis dan skor bertahan setelah program ditutup.
- [ ] Login dengan username baru dan lama berfungsi; skor lama tetap ada.
- [ ] Setiap game berisi 15 soal acak tanpa duplikat; dua game berturut-turut menghasilkan soal berbeda.
- [ ] Input selain A-D ditolak dan diminta ulang.
- [ ] Hasil menampilkan benar, salah, skor, dan skor tertinggi.
- [ ] Skor tertinggi tidak turun saat skor game baru lebih kecil.
- [ ] Leaderboard terurut benar lewat insertion sort buatan sendiri, serta menampilkan skor tertinggi & terendah (nilai ekstrim).
- [ ] Cari Pemain berhasil dengan linear search (sebagian nama) dan binary search (nama persis).
- [ ] Selection sort dipakai untuk menyiapkan data binary search.
- [ ] Kode memuat prosedur dan fungsi yang jelas terpisah.
- [ ] Laporan memuat flowchart dan diagram data.
- [ ] README menjelaskan cara menjalankan.

## 15. Pengembangan ke Depan

- Timer per soal dengan bonus kecepatan (10 poin dasar + sampai 5 poin bonus).
- Pilihan kategori dan tingkat kesulitan.
- Mode admin untuk menambah soal.
- Mengganti penyimpanan JSON dengan SQLite: cukup menulis ulang fungsi `muat...` dan `simpan...`, sedangkan sorting, searching, dan tampilan tidak berubah.
- Memecah `main.go` menjadi beberapa paket, lalu menambah server dan klien web atau online.
- Tampilan berwarna atau TUI dengan Bubble Tea.

## 16. Keputusan

**Sudah diputuskan:**

| Topik | Keputusan |
| --- | --- |
| Penyimpanan | File JSON, hanya library standar |
| Sorting | Insertion sort (leaderboard) dan selection sort (urut nama untuk binary search) |
| Searching | Linear search dan binary search |
| Laporan | Wajib menyertakan flowchart dan diagram data/ERD; tidak ada format atau template wajib dari dosen |
| Bank soal | Topik umum, disimpan di `soal.json` |
| Berkas kode | `soal.json` boleh terpisah dari `main.go` (kode aplikasi tetap satu file) |

Tidak ada pertanyaan yang masih terbuka. Seluruh keputusan di atas menjadi acuan pengerjaan.
