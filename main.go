package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

const (
	NMAX              = 100
	fileSoal          = "soal.json"
	filePemain        = "pemain.json"
	jumlahSoalPerGame = 15
)

// ===== TIPE DATA =====

type Soal struct {
	ID         int       `json:"id"`
	Teks       string    `json:"teks"`
	Opsi       [4]string `json:"opsi"`
	Jawaban    string    `json:"jawaban"`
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

// muatSoal membaca daftar soal dari file JSON lalu menyimpannya ke array statis tabSoal.
func muatSoal(path string) (tabSoal, int, error) {
	var T tabSoal
	var n int

	data, err := os.ReadFile(path)
	if err != nil {
		return T, 0, err
	}

	var sementara []Soal
	err = json.Unmarshal(data, &sementara)
	if err != nil {
		return T, 0, err
	}

	for i := 0; i < len(sementara) && i < NMAX; i++ {
		T[i] = sementara[i]
		n++
	}

	return T, n, nil
}

// muatPemain membaca daftar pemain dari file JSON ke array statis tabPemain.
func muatPemain(path string) (tabPemain, int, error) {
	var T tabPemain
	var n int

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return T, 0, nil
		}
		return T, 0, err
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return T, 0, nil
	}

	var sementara []Pemain
	err = json.Unmarshal(data, &sementara)
	if err != nil {
		return T, 0, err
	}

	for i := 0; i < len(sementara) && i < NMAX; i++ {
		T[i] = sementara[i]
		n++
	}

	return T, n, nil
}

// simpanPemain menulis data pemain (sebanyak n elemen) ke file JSON.
func simpanPemain(path string, T tabPemain, n int) error {
	data, err := json.MarshalIndent(T[:n], "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// ambilAtauBuatPemain mencari username di array T.
// Jika belum ada dan array belum penuh, pemain baru ditambahkan ke T dan *n bertambah 1.
func ambilAtauBuatPemain(T *tabPemain, n *int, username string) int {
	var i int
	nama := strings.ToLower(strings.TrimSpace(username))

	for i = 0; i < *n; i++ {
		if strings.ToLower(T[i].Username) == nama {
			return i
		}
	}

	if *n < NMAX {
		T[*n] = Pemain{
			Username:      nama,
			SkorTertinggi: 0,
			TotalMain:     0,
		}
		*n = *n + 1
		return *n - 1
	}

	return -1
}

// ===== LOGIKA =====

// validasiUsername memeriksa apakah panjang username 3-20 karakter
// dan hanya berisi huruf, angka, atau underscore (_).
func validasiUsername(s string) bool {
	var i int
	s = strings.TrimSpace(s)
	if len(s) < 3 || len(s) > 20 {
		return false
	}

	for i = 0; i < len(s); i++ {
		c := s[i]
		hurufKecil := c >= 'a' && c <= 'z'
		hurufBesar := c >= 'A' && c <= 'Z'
		angka := c >= '0' && c <= '9'
		underscore := c == '_'

		if !hurufKecil && !hurufBesar && !angka && !underscore {
			return false
		}
	}

	return true
}

// validasiJawaban memeriksa apakah input pengguna adalah A, B, C, atau D.
func validasiJawaban(input string) (string, bool) {
	bersih := strings.ToUpper(strings.TrimSpace(input))
	if bersih == "A" || bersih == "B" || bersih == "C" || bersih == "D" {
		return bersih, true
	}
	return "", false
}

// acakSoal mengacak salinan array soal lalu mengambil sebanyak jumlah soal.
func acakSoal(semua tabSoal, nTotal int, jumlah int) (tabSoal, int) {
	var hasil tabSoal
	var i, j int
	var temp Soal

	if nTotal <= 0 || jumlah <= 0 {
		return hasil, 0
	}

	// Karena tabSoal adalah array statis (passed by value), 'semua' sudah merupakan salinan.
	for i = nTotal - 1; i > 0; i-- {
		j = rand.Intn(i + 1)
		temp = semua[i]
		semua[i] = semua[j]
		semua[j] = temp
	}

	if jumlah > nTotal {
		jumlah = nTotal
	}

	for i = 0; i < jumlah; i++ {
		hasil[i] = semua[i]
	}

	return hasil, jumlah
}

func hitungSkor(benar int) int {
	return benar * 10
}

func perbaruiSkorTertinggi(p *Pemain, skorBaru int) bool {
	if skorBaru > p.SkorTertinggi {
		p.SkorTertinggi = skorBaru
		return true
	}
	return false
}

// ===== SORTING =====

// urutkanSkorInsertion mengurutkan pemain dari skor tertinggi ke terendah (Insertion Sort).
// Jika skor sama, diurutkan berdasarkan username A-Z.
func urutkanSkorInsertion(T *tabPemain, n int) {
	var i, j int
	var temp Pemain

	for i = 1; i < n; i++ {
		temp = T[i]
		j = i - 1

		for j >= 0 && (temp.SkorTertinggi > T[j].SkorTertinggi ||
			(temp.SkorTertinggi == T[j].SkorTertinggi && strings.ToLower(temp.Username) < strings.ToLower(T[j].Username))) {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}

// urutkanNamaSelection mengurutkan pemain berdasarkan username A-Z (Selection Sort).
func urutkanNamaSelection(T *tabPemain, n int) {
	var i, j, idxMin int
	var temp Pemain

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if strings.ToLower(T[j].Username) < strings.ToLower(T[idxMin].Username) {
				idxMin = j
			}
		}
		temp = T[i]
		T[i] = T[idxMin]
		T[idxMin] = temp
	}
}

// ===== NILAI EKSTRIM =====

// cariIndeksSkorMax mencari indeks pemain dengan skor tertinggi (maksimum) di array T.
func cariIndeksSkorMax(T tabPemain, n int) int {
	var i, idxMax int
	if n <= 0 {
		return -1
	}

	idxMax = 0
	for i = 1; i < n; i++ {
		if T[i].SkorTertinggi > T[idxMax].SkorTertinggi {
			idxMax = i
		}
	}
	return idxMax
}

// cariIndeksSkorMin mencari indeks pemain dengan skor terendah (minimum) di array T.
func cariIndeksSkorMin(T tabPemain, n int) int {
	var i, idxMin int
	if n <= 0 {
		return -1
	}

	idxMin = 0
	for i = 1; i < n; i++ {
		if T[i].SkorTertinggi < T[idxMin].SkorTertinggi {
			idxMin = i
		}
	}
	return idxMin
}

// ===== SEARCHING =====

// cariPemainLinear mencari semua pemain yang username-nya mengandung kata kunci (Sequential/Linear Search).
func cariPemainLinear(T tabPemain, n int, kata string) (tabPemain, int) {
	var hasil tabPemain
	var i, nHasil int

	kata = strings.ToLower(strings.TrimSpace(kata))
	if kata == "" {
		return hasil, 0
	}

	for i = 0; i < n; i++ {
		if strings.Contains(strings.ToLower(T[i].Username), kata) {
			hasil[nHasil] = T[i]
			nHasil++
		}
	}

	return hasil, nHasil
}

// cariPemainBinary mencari username persis pada array yang sudah terurut A-Z (Binary Search).
func cariPemainBinary(T tabPemain, n int, nama string) int {
	var kiri, kanan, tengah int
	target := strings.ToLower(strings.TrimSpace(nama))

	kiri = 0
	kanan = n - 1

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		namaTengah := strings.ToLower(T[tengah].Username)

		if namaTengah == target {
			return tengah
		} else if namaTengah < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return -1
}

// ===== TAMPILAN =====

func bacaBaris(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	teks, _ := reader.ReadString('\n')
	return strings.TrimSpace(teks)
}

func tampilkanMenu() {
	fmt.Println()
	fmt.Println("==============================")
	fmt.Println("          MENU UTAMA          ")
	fmt.Println("------------------------------")
	fmt.Println("1. Mulai Main")
	fmt.Println("2. Leaderboard")
	fmt.Println("3. Cari Pemain")
	fmt.Println("4. Keluar")
	fmt.Println("==============================")
}

func tampilkanSoal(s Soal, no, total int) {
	var i int
	huruf := [4]string{"A", "B", "C", "D"}

	fmt.Println()
	fmt.Println("==============================")
	fmt.Printf(" Soal %d/%d\n", no, total)
	fmt.Println("------------------------------")
	fmt.Printf(" %s\n\n", s.Teks)
	for i = 0; i < 4; i++ {
		fmt.Printf("  %s. %s\n", huruf[i], s.Opsi[i])
	}
	fmt.Println("==============================")
}

func tampilkanHasil(benar, salah, skor, tertinggi int) {
	total := benar + salah
	nilai := 0
	if total > 0 {
		nilai = (benar * 100) / total
	}

	fmt.Println()
	fmt.Println("==============================")
	fmt.Println("         HASIL KUIS           ")
	fmt.Println("------------------------------")
	fmt.Printf("Benar : %-5d Salah : %d\n", benar, salah)
	fmt.Printf("Skor  : %-5d Nilai : %d\n", skor, nilai)
	fmt.Printf("Skor tertinggimu: %d\n", tertinggi)
	fmt.Println("==============================")
}

// saringPemainAktif menyaring pemain agar yang skor tertinggi 0 dan total main 0 tidak ikut.
func saringPemainAktif(T tabPemain, n int) (tabPemain, int) {
	var hasil tabPemain
	var i, nHasil int

	for i = 0; i < n; i++ {
		if !(T[i].SkorTertinggi == 0 && T[i].TotalMain == 0) {
			hasil[nHasil] = T[i]
			nHasil++
		}
	}

	return hasil, nHasil
}

func tampilkanLeaderboard(T tabPemain, n int) {
	var i int

	fmt.Println()
	fmt.Println("==============================")
	fmt.Println("         LEADERBOARD          ")
	fmt.Println("==============================")

	aktif, nAktif := saringPemainAktif(T, n)
	if nAktif == 0 {
		fmt.Println("Belum ada data pemain yang sudah bermain.")
		return
	}

	// Cari nilai ekstrim sebelum array diurutkan.
	idxMax := cariIndeksSkorMax(aktif, nAktif)
	idxMin := cariIndeksSkorMin(aktif, nAktif)
	pemainMax := aktif[idxMax]
	pemainMin := aktif[idxMin]

	urutkanSkorInsertion(&aktif, nAktif)

	fmt.Printf("%-4s %-20s %-10s %-10s\n", "NO", "USERNAME", "SKOR MAX", "TOTAL MAIN")
	fmt.Println("------------------------------------------------")
	for i = 0; i < nAktif; i++ {
		fmt.Printf("%-4d %-20s %-10d %-10d\n", i+1, aktif[i].Username, aktif[i].SkorTertinggi, aktif[i].TotalMain)
	}
	fmt.Println("------------------------------------------------")
	fmt.Printf("Skor Tertinggi : %s (%d)\n", pemainMax.Username, pemainMax.SkorTertinggi)
	fmt.Printf("Skor Terendah  : %s (%d)\n", pemainMin.Username, pemainMin.SkorTertinggi)
}

func tampilkanReview(T tabJawabanSalah, n int) {
	var i int

	fmt.Println()
	fmt.Println("==============================")
	fmt.Println("     REVIEW JAWABAN SALAH     ")
	fmt.Println("==============================")

	for i = 0; i < n; i++ {
		fmt.Printf("\n%d. %s\n", i+1, T[i].Soal.Teks)
		fmt.Printf("   Jawabanmu     : %s\n", T[i].JawabanUser)
		fmt.Printf("   Jawaban benar : %s\n", T[i].Soal.Jawaban)
		fmt.Printf("   Penjelasan    : %s\n", T[i].Soal.Penjelasan)
	}
}

// ===== ALUR UTAMA =====

func mainkanGame(daftarSoal tabSoal, nSoal int, p *Pemain, reader *bufio.Reader) {
	var i, benar, salah, nSalah int
	var daftarSalah tabJawabanSalah

	soalGame, nGame := acakSoal(daftarSoal, nSoal, jumlahSoalPerGame)

	for i = 0; i < nGame; i++ {
		tampilkanSoal(soalGame[i], i+1, nGame)

		var jawabanValid string
		for {
			input := bacaBaris(reader, "Jawabanmu (A-D): ")
			jwb, ok := validasiJawaban(input)
			if ok {
				jawabanValid = jwb
				break
			}
			fmt.Println("Input tidak valid! Masukkan hanya huruf A, B, C, atau D.")
		}

		if jawabanValid == strings.ToUpper(soalGame[i].Jawaban) {
			benar++
		} else {
			salah++
			daftarSalah[nSalah] = JawabanSalah{
				Soal:        soalGame[i],
				JawabanUser: jawabanValid,
			}
			nSalah++
		}
	}

	skorBaru := hitungSkor(benar)
	p.TotalMain++
	rekorBaru := perbaruiSkorTertinggi(p, skorBaru)

	tampilkanHasil(benar, salah, skorBaru, p.SkorTertinggi)
	if rekorBaru {
		fmt.Println("Selamat! Kamu mencetak skor tertinggi baru!")
	}

	if nSalah > 0 {
		lihat := bacaBaris(reader, "Lihat review jawaban salah? [Y/N]: ")
		if strings.ToUpper(lihat) == "Y" {
			tampilkanReview(daftarSalah, nSalah)
		}
	} else {
		fmt.Println("Luar biasa! Semua jawabanmu benar!")
	}
}

func menuCariPemain(T tabPemain, n int, reader *bufio.Reader) {
	var i int

	if n == 0 {
		fmt.Println("\nBelum ada data pemain untuk dicari.")
		return
	}

	fmt.Println()
	fmt.Println("==============================")
	fmt.Println("         CARI PEMAIN          ")
	fmt.Println("------------------------------")
	fmt.Println("1. Sebagian nama (Linear Search)")
	fmt.Println("2. Nama persis (Binary Search)")
	fmt.Println("==============================")

	mode := bacaBaris(reader, "Pilih metode [1/2]: ")
	switch mode {
	case "1":
		kata := bacaBaris(reader, "Masukkan kata kunci username: ")
		hasil, nHasil := cariPemainLinear(T, n, kata)
		if nHasil == 0 {
			fmt.Println("Pemain tidak ditemukan.")
			return
		}
		fmt.Printf("\nDitemukan %d pemain:\n", nHasil)
		for i = 0; i < nHasil; i++ {
			fmt.Printf("- %s | Skor Tertinggi: %d | Total Main: %d\n", hasil[i].Username, hasil[i].SkorTertinggi, hasil[i].TotalMain)
		}
	case "2":
		nama := bacaBaris(reader, "Masukkan username persis: ")
		// T diterima by value, jadi pengurutan tidak mengubah urutan asli di main.
		urutkanNamaSelection(&T, n)

		idx := cariPemainBinary(T, n, nama)
		if idx == -1 {
			fmt.Println("Pemain tidak ditemukan.")
			return
		}
		fmt.Printf("\nPemain ditemukan:\n- %s | Skor Tertinggi: %d | Total Main: %d\n", T[idx].Username, T[idx].SkorTertinggi, T[idx].TotalMain)
	default:
		fmt.Println("Pilihan metode tidak valid.")
	}
}

func main() {
	daftarSoal, nSoal, err := muatSoal(fileSoal)
	if err != nil {
		fmt.Printf("Gagal memuat %s: %v\n", fileSoal, err)
		fmt.Println("Pastikan file soal.json ada dan format JSON-nya benar.")
		return
	}
	if nSoal == 0 {
		fmt.Println("Bank soal kosong. Tambahkan soal ke soal.json terlebih dahulu.")
		return
	}

	daftarPemain, nPemain, err := muatPemain(filePemain)
	if err != nil {
		fmt.Printf("Gagal memuat %s: %v\n", filePemain, err)
		return
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("=========================================")
	fmt.Println("   SELAMAT DATANG DI KUIS EDUKASI CLI    ")
	fmt.Println("=========================================")

	var username string
	for {
		input := bacaBaris(reader, "Masukkan username (3-20 huruf/angka/_): ")
		if validasiUsername(input) {
			username = strings.ToLower(input)
			break
		}
		fmt.Println("Username tidak valid! Gunakan 3-20 karakter (huruf, angka, atau _).")
	}

	jumlahSebelum := nPemain
	idxPemain := ambilAtauBuatPemain(&daftarPemain, &nPemain, username)
	if idxPemain == -1 {
		fmt.Println("Maaf, kapasitas data pemain sudah penuh.")
		return
	}

	if nPemain > jumlahSebelum {
		fmt.Printf("Halo %s! Akun baru berhasil dibuat.\n", daftarPemain[idxPemain].Username)
		if err := simpanPemain(filePemain, daftarPemain, nPemain); err != nil {
			fmt.Printf("Peringatan: gagal menyimpan %s: %v\n", filePemain, err)
		}
	} else {
		p := daftarPemain[idxPemain]
		fmt.Printf("Selamat datang kembali, %s! (Skor tertinggi: %d, Total main: %d)\n", p.Username, p.SkorTertinggi, p.TotalMain)
	}

	for {
		tampilkanMenu()
		pilihan := bacaBaris(reader, "Pilih [1/2/3/4]: ")

		switch pilihan {
		case "1":
			mainkanGame(daftarSoal, nSoal, &daftarPemain[idxPemain], reader)
			if err := simpanPemain(filePemain, daftarPemain, nPemain); err != nil {
				fmt.Printf("Peringatan: gagal menyimpan data pemain: %v\n", err)
			}
		case "2":
			tampilkanLeaderboard(daftarPemain, nPemain)
		case "3":
			menuCariPemain(daftarPemain, nPemain, reader)
		case "4":
			fmt.Println("Terima kasih sudah bermain! Sampai jumpa.")
			return
		default:
			fmt.Println("Pilihan tidak valid! Silakan pilih 1, 2, 3, atau 4.")
		}
	}
}
