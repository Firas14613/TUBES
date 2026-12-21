package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidasiUsername(t *testing.T) {
	if !validasiUsername("andi_123") {
		t.Error("andi_123 seharusnya valid")
	}
	if !validasiUsername("abc") {
		t.Error("abc (3 karakter) seharusnya valid")
	}
	if validasiUsername("ab") {
		t.Error("ab (terlalu pendek) seharusnya tidak valid")
	}
	if validasiUsername("abcdefghijklmnopqrstu") {
		t.Error("21 karakter seharusnya tidak valid")
	}
	if validasiUsername("andi-budi") {
		t.Error("tanda hubung '-' seharusnya tidak valid")
	}
	if validasiUsername("andi budi") {
		t.Error("spasi di tengah seharusnya tidak valid")
	}
}

func TestValidasiJawaban(t *testing.T) {
	jwb, ok := validasiJawaban("a")
	if !ok || jwb != "A" {
		t.Errorf("input 'a' harus valid dan jadi 'A', dapat %q (%v)", jwb, ok)
	}

	jwb, ok = validasiJawaban("  b ")
	if !ok || jwb != "B" {
		t.Errorf("input '  b ' harus valid dan jadi 'B', dapat %q (%v)", jwb, ok)
	}

	kasusSalah := [5]string{"E", "", "   ", "AB", "1"}
	for i := 0; i < len(kasusSalah); i++ {
		if _, ok := validasiJawaban(kasusSalah[i]); ok {
			t.Errorf("input %q seharusnya tidak valid", kasusSalah[i])
		}
	}
}

func TestHitungSkorDanPerbarui(t *testing.T) {
	if hitungSkor(0) != 0 {
		t.Error("0 benar harus 0")
	}
	if hitungSkor(15) != 150 {
		t.Error("15 benar harus 150")
	}

	p := Pemain{Username: "andi", SkorTertinggi: 90}
	if perbaruiSkorTertinggi(&p, 80) {
		t.Error("skor 80 tidak boleh mengganti 90")
	}
	if p.SkorTertinggi != 90 {
		t.Errorf("skor tertinggi harus tetap 90, dapat %d", p.SkorTertinggi)
	}

	if !perbaruiSkorTertinggi(&p, 95) {
		t.Error("skor 95 harus mengganti 90")
	}
	if p.SkorTertinggi != 95 {
		t.Errorf("skor tertinggi harus jadi 95, dapat %d", p.SkorTertinggi)
	}
}

func TestAcakSoal(t *testing.T) {
	var semua tabSoal
	for i := 0; i < 20; i++ {
		semua[i] = Soal{ID: i + 1}
	}

	hasil, nHasil := acakSoal(semua, 20, 15)
	if nHasil != 15 {
		t.Fatalf("panjang harus 15, dapat %d", nHasil)
	}

	var sudahAda [21]bool
	for i := 0; i < nHasil; i++ {
		if sudahAda[hasil[i].ID] {
			t.Errorf("ada soal duplikat dengan ID %d", hasil[i].ID)
		}
		sudahAda[hasil[i].ID] = true
	}

	_, nSedikit := acakSoal(semua, 5, 15)
	if nSedikit != 5 {
		t.Errorf("jika bank soal cuma 5, harus mengembalikan 5, dapat %d", nSedikit)
	}
}

func TestUrutkanSkorInsertion(t *testing.T) {
	var daftar tabPemain
	daftar[0] = Pemain{Username: "citra", SkorTertinggi: 90}
	daftar[1] = Pemain{Username: "andi", SkorTertinggi: 90}
	daftar[2] = Pemain{Username: "budi", SkorTertinggi: 120}
	daftar[3] = Pemain{Username: "dodi", SkorTertinggi: 50}

	urutkanSkorInsertion(&daftar, 4)

	urutan := [4]string{"budi", "andi", "citra", "dodi"}
	for i := 0; i < 4; i++ {
		if daftar[i].Username != urutan[i] {
			t.Errorf("posisi %d harus %s, dapat %s", i, urutan[i], daftar[i].Username)
		}
	}
}

func TestUrutkanNamaSelectionDanBinarySearch(t *testing.T) {
	var daftar tabPemain
	daftar[0] = Pemain{Username: "zaki", SkorTertinggi: 40}
	daftar[1] = Pemain{Username: "andi", SkorTertinggi: 100}
	daftar[2] = Pemain{Username: "budi", SkorTertinggi: 80}
	daftar[3] = Pemain{Username: "anto", SkorTertinggi: 70}

	urutkanNamaSelection(&daftar, 4)

	urutan := [4]string{"andi", "anto", "budi", "zaki"}
	for i := 0; i < 4; i++ {
		if daftar[i].Username != urutan[i] {
			t.Errorf("posisi %d harus %s, dapat %s", i, urutan[i], daftar[i].Username)
		}
	}

	if idx := cariPemainBinary(daftar, 4, "andi"); idx != 0 {
		t.Errorf("andi harus di indeks 0, dapat %d", idx)
	}
	if idx := cariPemainBinary(daftar, 4, "zaki"); idx != 3 {
		t.Errorf("zaki harus di indeks 3, dapat %d", idx)
	}
	if idx := cariPemainBinary(daftar, 4, "tidakada"); idx != -1 {
		t.Errorf("tidakada harus -1, dapat %d", idx)
	}
}

func TestCariIndeksSkorEkstrim(t *testing.T) {
	var kosong tabPemain
	if idx := cariIndeksSkorMax(kosong, 0); idx != -1 {
		t.Errorf("array kosong harus -1, dapat %d", idx)
	}
	if idx := cariIndeksSkorMin(kosong, 0); idx != -1 {
		t.Errorf("array kosong harus -1, dapat %d", idx)
	}

	var daftar tabPemain
	daftar[0] = Pemain{Username: "andi", SkorTertinggi: 80}
	daftar[1] = Pemain{Username: "budi", SkorTertinggi: 130}
	daftar[2] = Pemain{Username: "citra", SkorTertinggi: 40}

	if idxMax := cariIndeksSkorMax(daftar, 3); idxMax != 1 {
		t.Errorf("indeks skor max harus 1 (budi), dapat %d", idxMax)
	}
	if idxMin := cariIndeksSkorMin(daftar, 3); idxMin != 2 {
		t.Errorf("indeks skor min harus 2 (citra), dapat %d", idxMin)
	}
}

func TestSaringPemainAktif(t *testing.T) {
	var daftar tabPemain
	daftar[0] = Pemain{Username: "baru", SkorTertinggi: 0, TotalMain: 0}
	daftar[1] = Pemain{Username: "andi", SkorTertinggi: 80, TotalMain: 1}
	daftar[2] = Pemain{Username: "nol_tapi_main", SkorTertinggi: 0, TotalMain: 1}

	aktif, nAktif := saringPemainAktif(daftar, 3)
	if nAktif != 2 {
		t.Fatalf("harus tersisa 2 pemain aktif, dapat %d", nAktif)
	}
	if aktif[0].Username != "andi" || aktif[1].Username != "nol_tapi_main" {
		t.Errorf("hasil penyaringan tidak sesuai: %+v", aktif[:nAktif])
	}
}

func TestCariPemainLinear(t *testing.T) {
	var daftar tabPemain
	daftar[0] = Pemain{Username: "andi_01"}
	daftar[1] = Pemain{Username: "budi"}
	daftar[2] = Pemain{Username: "sandra"}

	_, nHasil := cariPemainLinear(daftar, 3, "AND")
	if nHasil != 2 {
		t.Errorf("harus menemukan 2 pemain (andi_01 dan sandra), dapat %d", nHasil)
	}

	_, nKosong := cariPemainLinear(daftar, 3, "xyz")
	if nKosong != 0 {
		t.Errorf("harus 0 hasil, dapat %d", nKosong)
	}
}

func TestFileJSONPemain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pemain.json")

	daftar, n, err := muatPemain(path)
	if err != nil {
		t.Fatalf("muatPemain file belum ada seharusnya tidak error: %v", err)
	}
	if n != 0 {
		t.Errorf("harus kosong, dapat %d", n)
	}

	daftar[n] = Pemain{Username: "andi", SkorTertinggi: 110, TotalMain: 1}
	n++
	if err := simpanPemain(path, daftar, n); err != nil {
		t.Fatalf("gagal simpanPemain: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file pemain.json seharusnya ada: %v", err)
	}

	muatUlang, nUlang, err := muatPemain(path)
	if err != nil || nUlang != 1 || muatUlang[0].SkorTertinggi != 110 {
		t.Errorf("data yang dimuat ulang tidak sesuai: %+v (n=%d), err=%v", muatUlang, nUlang, err)
	}
}
