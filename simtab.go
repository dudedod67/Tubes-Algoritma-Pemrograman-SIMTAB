package main

import "fmt"

const NMAX int = 100
type tagihan struct {
	nama     string
	kategori string
	nominal  int
	tanggal  int
	bulan    int
	tahun    int
	status   string
}
type arrTagihan [NMAX]tagihan

var daftar arrTagihan

func main() {
	var n int
	var pilihan int

	n = 0
	pilihan = -1

	for pilihan != 0 {
		tampilMenu()
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahTagihan(&daftar, &n)
		case 2:
			ubahTagihan(&daftar, n)
		case 3:
			hapusTagihan(&daftar, &n)
		case 4:
			cariSequential(&daftar, n)
		case 5:
			cariBinary(&daftar, n)
		case 6:
			tampilSemua(&daftar, n)
		case 7:
			tampilUrutTanggalSelection(&daftar, n)
		case 8:
			tampilUrutTanggalInsertion(&daftar, n)
		case 9:
			tampilStatistik(&daftar, n)
		case 0:
			fmt.Println("Program selesai.")
		default:
			fmt.Println("Pilihan tidak tersedia.")
		}
	}
}

func tampilMenu() {
	fmt.Println()
	fmt.Println("===== SIMTAB - Manajemen Tagihan Bulanan =====")
	fmt.Println("1. Tambah tagihan")
	fmt.Println("2. Ubah tagihan")
	fmt.Println("3. Hapus tagihan")
	fmt.Println("4. Cari tagihan - Sequential Search")
	fmt.Println("5. Cari tagihan - Binary Search")
	fmt.Println("6. Tampilkan semua tagihan")
	fmt.Println("7. Urutkan jatuh tempo - Selection Sort")
	fmt.Println("8. Urutkan jatuh tempo - Insertion Sort")
	fmt.Println("9. Statistik pembayaran")
	fmt.Println("0. Keluar")
	fmt.Print("Pilih menu: ")
}

func inputTagihan(t *tagihan) {
	fmt.Print("Nama tagihan (tanpa spasi): ")
	fmt.Scan(&t.nama)
	fmt.Print("Kategori (contoh: listrik/internet/air): ")
	fmt.Scan(&t.kategori)
	fmt.Print("Nominal biaya: ")
	fmt.Scan(&t.nominal)
	fmt.Print("Tanggal jatuh tempo: ")
	fmt.Scan(&t.tanggal)
	fmt.Print("Bulan jatuh tempo: ")
	fmt.Scan(&t.bulan)
	fmt.Print("Tahun jatuh tempo: ")
	fmt.Scan(&t.tahun)
	fmt.Print("Status (lunas/belum): ")
	fmt.Scan(&t.status)
}

func tambahTagihan(A *arrTagihan, n *int) {
	var jumlah int
	var i int

	fmt.Print("Berapa data tagihan yang ingin ditambahkan? ")
	fmt.Scan(&jumlah)

	if jumlah <= 0 {
		fmt.Println("Jumlah input tidak valid.")
		return
	}

	if *n+jumlah > NMAX {
		fmt.Println("Kapasitas tidak mencukupi.")
		fmt.Println("Sisa kapasitas:", NMAX-*n)
		return
	}

	for i = 0; i < jumlah; i++ {
		fmt.Printf("\nInput data tagihan ke-%d\n", i+1)
		inputTagihan(&A[*n])
		*n = *n + 1
	}

	fmt.Printf("%d data berhasil ditambahkan.\n", jumlah)
}

func ubahTagihan(A *arrTagihan, n int) {
	var nama string
	var metode int
	var idx int

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Print("Masukkan nama tagihan yang ingin diubah: ")
		fmt.Scan(&nama)
		fmt.Print("Metode cari (1. Sequential, 2. Binary): ")
		fmt.Scan(&metode)

		idx = -1
		if metode == 1 {
			idx = sequentialSearchNama(A, n, nama)
		} else if metode == 2 {
			insertionSortNamaAsc(A, n)
			idx = binarySearchNama(A, n, nama)
		}

		if idx != -1 {
			fmt.Println("Data lama:")
			tampilJudul()
			tampilSatu(A, idx, idx+1)
			fmt.Println("Masukkan data baru:")
			inputTagihan(&A[idx])
			fmt.Println("Data berhasil diubah.")
		} else {
			fmt.Println("Data tidak ditemukan.")
		}
	}
}

func hapusTagihan(A *arrTagihan, n *int) {
	var nama string
	var metode int
	var idx int
	var i int

	if *n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Print("Masukkan nama tagihan yang ingin dihapus: ")
		fmt.Scan(&nama)
		fmt.Print("Metode cari (1. Sequential, 2. Binary): ")
		fmt.Scan(&metode)

		idx = -1
		if metode == 1 {
			idx = sequentialSearchNama(A, *n, nama)
		} else if metode == 2 {
			insertionSortNamaAsc(A, *n)
			idx = binarySearchNama(A, *n, nama)
		}

		if idx != -1 {
			for i = idx; i < *n-1; i++ {
				A[i] = A[i+1]
			}
			*n = *n - 1
			fmt.Println("Data berhasil dihapus.")
		} else {
			fmt.Println("Data tidak ditemukan.")
		}
	}
}

func cariSequential(A *arrTagihan, n int) {
	var pilihan int
	var keyword string
	var i int
	var ditemukan bool

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Println("\nCari berdasarkan:")
		fmt.Println("1. Nama tagihan")
		fmt.Println("2. Kategori")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)
		fmt.Print("Masukkan kata kunci: ")
		fmt.Scan(&keyword)

		ditemukan = false
		for i = 0; i < n; i++ {
			if pilihan == 1 && A[i].nama == keyword {
				if !ditemukan {
					tampilJudul()
				}
				ditemukan = true
				tampilSatu(A, i, i+1)
			} else if pilihan == 2 && A[i].kategori == keyword {
				if !ditemukan {
					tampilJudul()
				}
				ditemukan = true
				tampilSatu(A, i, i+1)
			}
		}

		if !ditemukan {
			fmt.Println("Data tidak ditemukan.")
		}
	}
}

func cariBinary(A *arrTagihan, n int) {
	var pilihan int
	var keyword string
	var idx int
	var kiri int
	var kanan int
	var i int

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Println("\nCari berdasarkan:")
		fmt.Println("1. Nama tagihan")
		fmt.Println("2. Kategori")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)
		fmt.Print("Masukkan kata kunci: ")
		fmt.Scan(&keyword)

		idx = -1
		if pilihan == 1 {
			insertionSortNamaAsc(A, n)
			idx = binarySearchNama(A, n, keyword)
			if idx != -1 {
				tampilJudul()
				tampilSatu(A, idx, idx+1)
			} else {
				fmt.Println("Data tidak ditemukan.")
			}
		} else if pilihan == 2 {
			selectionSortKategoriAsc(A, n)
			idx = binarySearchKategori(A, n, keyword)
			if idx != -1 {
				kiri = idx
				kanan = idx
				for kiri-1 >= 0 && A[kiri-1].kategori == keyword {
					kiri = kiri - 1
				}
				for kanan+1 < n && A[kanan+1].kategori == keyword {
					kanan = kanan + 1
				}
				tampilJudul()
				for i = kiri; i <= kanan; i++ {
					tampilSatu(A, i, i+1)
				}
			} else {
				fmt.Println("Data tidak ditemukan.")
			}
		} else {
			fmt.Println("Pilihan tidak tersedia.")
		}
	}
}

func sequentialSearchNama(A *arrTagihan, n int, cari string) int {
	var i int
	var idx int

	idx = -1
	for i = 0; i < n && idx == -1; i++ {
		if A[i].nama == cari {
			idx = i
		}
	}
	return idx
}

func binarySearchNama(A *arrTagihan, n int, cari string) int {
	var low int
	var high int
	var mid int
	var idx int

	low = 0
	high = n - 1
	idx = -1

	for low <= high && idx == -1 {
		mid = (low + high) / 2
		if A[mid].nama == cari {
			idx = mid
		} else if cari < A[mid].nama {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return idx
}

func binarySearchKategori(A *arrTagihan, n int, cari string) int {
	var low int
	var high int
	var mid int
	var idx int

	low = 0
	high = n - 1
	idx = -1

	for low <= high && idx == -1 {
		mid = (low + high) / 2
		if A[mid].kategori == cari {
			idx = mid
		} else if cari < A[mid].kategori {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return idx
}

func nilaiTanggal(t tagihan) int {
	return t.tahun*10000 + t.bulan*100 + t.tanggal
}

func selectionSortTanggal(A *arrTagihan, n int, asc bool) {
	var i int
	var j int
	var idx int
	var temp tagihan

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if asc && nilaiTanggal(A[j]) < nilaiTanggal(A[idx]) {
				idx = j
			} else if !asc && nilaiTanggal(A[j]) > nilaiTanggal(A[idx]) {
				idx = j
			}
		}
		temp = A[i]
		A[i] = A[idx]
		A[idx] = temp
	}
}

func insertionSortTanggal(A *arrTagihan, n int, asc bool) {
	var i int
	var j int
	var temp tagihan

	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		if asc {
			for j >= 0 && nilaiTanggal(temp) < nilaiTanggal(A[j]) {
				A[j+1] = A[j]
				j = j - 1
			}
		} else {
			for j >= 0 && nilaiTanggal(temp) > nilaiTanggal(A[j]) {
				A[j+1] = A[j]
				j = j - 1
			}
		}
		A[j+1] = temp
	}
}

func insertionSortNamaAsc(A *arrTagihan, n int) {
	var i int
	var j int
	var temp tagihan

	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && temp.nama < A[j].nama {
			A[j+1] = A[j]
			j = j - 1
		}
		A[j+1] = temp
	}
}

func selectionSortKategoriAsc(A *arrTagihan, n int) {
	var i int
	var j int
	var idx int
	var temp tagihan

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if A[j].kategori < A[idx].kategori {
				idx = j
			}
		}
		temp = A[i]
		A[i] = A[idx]
		A[idx] = temp
	}
}

func tampilUrutTanggalSelection(A *arrTagihan, n int) {
	var urutan int

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Print("Urutan (1. Ascending/terdekat, 2. Descending/terjauh): ")
		fmt.Scan(&urutan)
		if urutan == 1 {
			selectionSortTanggal(A, n, true)
		} else {
			selectionSortTanggal(A, n, false)
		}
		tampilSemua(A, n)
	}
}

func tampilUrutTanggalInsertion(A *arrTagihan, n int) {
	var urutan int

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Print("Urutan (1. Ascending/terdekat, 2. Descending/terjauh): ")
		fmt.Scan(&urutan)
		if urutan == 1 {
			insertionSortTanggal(A, n, true)
		} else {
			insertionSortTanggal(A, n, false)
		}
		tampilSemua(A, n)
	}
}

func tampilJudul() {
	fmt.Printf("%-4s %-15s %-15s %-10s %-12s %-10s\n", "No", "Nama", "Kategori", "Nominal", "JatuhTempo", "Status")
}

func tampilSatu(A *arrTagihan, i int, no int) {
	fmt.Printf("%-4d %-15s %-15s %-10d %02d-%02d-%04d   %-10s\n", no, A[i].nama, A[i].kategori, A[i].nominal, A[i].tanggal, A[i].bulan, A[i].tahun, A[i].status)
}

func tampilSemua(A *arrTagihan, n int) {
	var i int

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		tampilJudul()
		for i = 0; i < n; i++ {
			tampilSatu(A, i, i+1)
		}
	}
}

func tampilStatistik(A *arrTagihan, n int) {
	var i int
	var totalBelum int
	var totalSemua int
	var jumlahLunas int
	var persenLunas float64

	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		totalBelum = 0
		totalSemua = 0
		jumlahLunas = 0

		for i = 0; i < n; i++ {
			totalSemua = totalSemua + A[i].nominal
			if A[i].status == "lunas" {
				jumlahLunas = jumlahLunas + 1
			} else {
				totalBelum = totalBelum + A[i].nominal
			}
		}

		persenLunas = float64(jumlahLunas) * 100.0 / float64(n)

		fmt.Println("\n===== Statistik Tagihan =====")
		fmt.Println("Total seluruh tagihan       :", totalSemua)
		fmt.Println("Total yang harus dibayar    :", totalBelum)
		fmt.Println("Jumlah tagihan              :", n)
		fmt.Println("Jumlah tagihan lunas        :", jumlahLunas)
		fmt.Printf("Persentase tagihan lunas    : %.2f%%\n", persenLunas)
	}
}
