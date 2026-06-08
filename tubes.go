package main

import (
	"fmt"
	"os"
	"os/exec"
)

const MAX_WARGA = 100
const MAX_SETORAN = 50

type Setoran struct {
	MingguKe int
	Tanggal  string
	Berat    float64
}

type Warga struct {
	ID         int
	Nama       string
	TotalBerat float64
	LogSetoran [MAX_SETORAN]Setoran
	JmlSetoran int
}

type ArrWarga [MAX_WARGA]Warga

func main() {
	var dataWarga ArrWarga
	var nWarga int = 0
	var pilihan int
	var berjalan bool
	berjalan = true
	inisialisasiDataAwal(&dataWarga, &nWarga)

	for berjalan == true {
		fmt.Println("\n========================================")
		fmt.Println("              WASTE-TRACK   ")
		fmt.Println("========================================")
		fmt.Println("1. Tambah Data Warga")
		fmt.Println("2. Ubah Data Warga")
		fmt.Println("3. Hapus Data Warga")
		fmt.Println("4. Catat Setoran Sampah")
		fmt.Println("5. Cari Warga (Sequential Search - Nama)")
		fmt.Println("6. Cari Warga (Binary Search - ID)")
		fmt.Println("7. Urutkan Warga (Berdasarkan Berat Terbanyak)")
		fmt.Println("8. Statistik Mingguan")
		fmt.Println("9. Tampilkan Semua Data Warga")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahWarga(&dataWarga, &nWarga)
		case 2:
			ubahWarga(&dataWarga, nWarga)
		case 3:
			hapusWarga(&dataWarga, &nWarga)
		case 4:
			catatSetoran(&dataWarga, nWarga)
		case 5:
			cariSequentialNama(dataWarga, nWarga)
		case 6:
			cariBinaryID(&dataWarga, nWarga)
		case 7:
			menuUrutkanWarga(&dataWarga, nWarga)
		case 8:
			statistikMingguan(dataWarga, nWarga)
		case 9:
			tampilkanData(dataWarga, nWarga)
		case 0:
			clearScreen()
			fmt.Println("Terima kasih telah menggunakan Waste-Track!")
			berjalan = false 
		}
	}
}

func clearScreen(){
	var cmd *exec.Cmd
	cmd = exec.Command("cmd", "/c", "cls")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func inisialisasiDataAwal(data *ArrWarga, n *int) {
	data[0].ID = 1234
	data[0].Nama = "Budi"
	data[0].TotalBerat = 15.5
	data[0].JmlSetoran = 2
	data[0].LogSetoran[0] = Setoran{MingguKe: 1, Tanggal: "10-05-2026", Berat: 5.5}
	data[0].LogSetoran[1] = Setoran{MingguKe: 2, Tanggal: "17-05-2026", Berat: 10.0}

	data[1].ID = 2345
	data[1].Nama = "Siti"
	data[1].TotalBerat = 8.0
	data[1].JmlSetoran = 1
	data[1].LogSetoran[0] = Setoran{MingguKe: 1, Tanggal: "11-05-2026", Berat: 8.0}

	data[2].ID = 3456
	data[2].Nama = "Joko"
	data[2].TotalBerat = 20.2
	data[2].JmlSetoran = 1
	data[2].LogSetoran[0] = Setoran{MingguKe: 2, Tanggal: "18-05-2026", Berat: 20.2}

	data[3].ID = 4567
	data[3].Nama = "Rina"
	data[3].TotalBerat = 12.0
	data[3].JmlSetoran = 1
	data[3].LogSetoran[0] = Setoran{MingguKe: 1, Tanggal: "12-05-2026", Berat: 12.0}

	data[4].ID = 5678
	data[4].Nama = "Andi"
	data[4].TotalBerat = 5.5
	data[4].JmlSetoran = 1
	data[4].LogSetoran[0] = Setoran{MingguKe: 3, Tanggal: "25-05-2026", Berat: 5.5}

	data[5].ID = 6789
	data[5].Nama = "Maya"
	data[5].TotalBerat = 30.0
	data[5].JmlSetoran = 2
	data[5].LogSetoran[0] = Setoran{MingguKe: 1, Tanggal: "09-05-2026", Berat: 15.0}
	data[5].LogSetoran[1] = Setoran{MingguKe: 2, Tanggal: "16-05-2026", Berat: 15.0}

	data[6].ID = 7890
	data[6].Nama = "Dedi"
	data[6].TotalBerat = 2.5
	data[6].JmlSetoran = 1
	data[6].LogSetoran[0] = Setoran{MingguKe: 2, Tanggal: "17-05-2026", Berat: 2.5}

	data[7].ID = 2134
	data[7].Nama = "Roni"
	data[7].TotalBerat = 18.0
	data[7].JmlSetoran = 1
	data[7].LogSetoran[0] = Setoran{MingguKe: 3, Tanggal: "26-05-2026", Berat: 18.0}

	data[8].ID = 3245
	data[8].Nama = "Siska"
	data[8].TotalBerat = 7.5
	data[8].JmlSetoran = 1
	data[8].LogSetoran[0] = Setoran{MingguKe: 1, Tanggal: "13-05-2026", Berat: 7.5}

	data[9].ID = 4356
	data[9].Nama = "Yudi"
	data[9].TotalBerat = 11.2
	data[9].JmlSetoran = 1
	data[9].LogSetoran[0] = Setoran{MingguKe: 2, Tanggal: "19-05-2026", Berat: 11.2}

	*n = 10
}

func cariIndexByID(data ArrWarga, n int, id int) int {
	var hasilIdx, i int
	hasilIdx = -1
	for i = 0; i < n; i++ {
		if data[i].ID == id {
			hasilIdx = i
		}
	}
	return hasilIdx
}

func tambahWarga(data *ArrWarga, n *int) {
	clearScreen()
	fmt.Println("--- Tambah Data Warga ---")
	if *n >= MAX_WARGA {
		fmt.Println("Kapasitas penyimpanan data warga sudah penuh!")
	} else {
		var w Warga
		fmt.Print("Masukkan ID Warga: ")
		fmt.Scan(&w.ID)

		fmt.Print("Masukkan Nama Warga (Tanpa Spasi): ")
		fmt.Scan(&w.Nama)

		w.TotalBerat = 0
		w.JmlSetoran = 0

		data[*n] = w
		*n++
		fmt.Println("== Data warga berhasil ditambahkan! ==")
	}
}

func ubahWarga(data *ArrWarga, n int) {
	clearScreen()
	fmt.Println("--- Ubah Data Warga ---")
	var id, idx int
	fmt.Print("Masukkan ID Warga yang akan diubah: ")
	fmt.Scan(&id)

	idx = cariIndexByID(*data, n, id)
	
	if idx == -1 {
		fmt.Println("Data warga tidak ditemukan.")
	} else {
		fmt.Print("Masukkan Nama Baru (Tanpa Spasi): ")
		fmt.Scan(&data[idx].Nama)
		fmt.Println("== Data warga berhasil diubah! ==")
	}
}

func hapusWarga(data *ArrWarga, n *int) {
	clearScreen()
	fmt.Println("--- Hapus Data Warga ---")
	var id, idx, i int
	fmt.Print("Masukkan ID Warga yang akan dihapus: ")
	fmt.Scan(&id)

	idx = cariIndexByID(*data, *n, id)
	
	if idx == -1 {
		fmt.Println("Data warga tidak ditemukan.")
	} else {
		for i = idx; i < *n-1; i++ {
			data[i] = data[i+1]
		}
		*n--
		fmt.Println("== Data warga berhasil dihapus! ==")
	}
}

func catatSetoran(data *ArrWarga, n int) {
	clearScreen()
	fmt.Println("--- Catat Setoran Sampah ---")
	var id, idx, jml int
	var s Setoran
	fmt.Print("Masukkan ID Warga: ")
	fmt.Scan(&id)

	idx = cariIndexByID(*data, n, id)
	
	if idx == -1 {
		fmt.Println("Data warga tidak ditemukan.")
	} else {
		jml = data[idx].JmlSetoran
	if jml >= MAX_SETORAN {
		fmt.Println("Log setoran untuk warga ini sudah penuh!")
	} else {
		fmt.Print("Setoran untuk Minggu ke-: ")
		fmt.Scan(&s.MingguKe)
			
		fmt.Print("Masukkan Tanggal (DD-MM-YYYY): ")
		fmt.Scan(&s.Tanggal)
			
		fmt.Print("Masukkan Berat Sampah (kg): ")
		fmt.Scan(&s.Berat)

		data[idx].LogSetoran[jml] = s
		data[idx].JmlSetoran++
		data[idx].TotalBerat += s.Berat
		fmt.Println("== Setoran berhasil dicatat! ==")
		}
	}
}

func cariSequentialNama(data ArrWarga, n int) {
	clearScreen()
	fmt.Println("--- Pencarian Warga Berdasarkan Nama ---")
	var i int
	var nama string
	fmt.Print("Masukkan Nama Warga yang dicari): ")
	fmt.Scan(&nama)

	var ditemukan bool = false
	for i = 0; i < n; i++ {
		if data[i].Nama == nama {
			fmt.Printf("Ditemukan: ID: %d | Nama: %s | Total Berat: %.2f kg\n", data[i].ID, data[i].Nama, data[i].TotalBerat)
			ditemukan = true
		}
	}
	
	if ditemukan == false {
		fmt.Println("Warga dengan nama tersebut tidak ditemukan.")
	}
}

func sortIDAscending(data *ArrWarga, n int) {
	var i, j int
	var key Warga
	for i = 1; i < n; i++ {
		key = data[i]
		j = i - 1
		for j >= 0 && data[j].ID > key.ID {
			data[j + 1] = data[j]
			j--
		}
		data[j + 1] = key
	}
}

func cariBinaryID(data *ArrWarga, n int) {
	clearScreen()
	fmt.Println("--- Pencarian Warga Berdasarkan ID ---")
	var id int
	fmt.Print("Masukkan ID Warga yang dicari: ")
	fmt.Scan(&id)

	sortIDAscending(data, n)

	var low int = 0
	var high int = n - 1
	var idx int = -1

	for low <= high && idx == -1 {
		var mid int = low + (high - low)/2
		if data[mid].ID == id {
			idx = mid
		} else if data[mid].ID < id {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	if idx != -1 {
		fmt.Printf("Ditemukan: ID: %d | Nama: %s | Total Berat: %.2f kg\n", data[idx].ID, data[idx].Nama, data[idx].TotalBerat)
	} else {
		fmt.Println("Warga dengan ID tersebut tidak ditemukan.")
	}
}

func menuUrutkanWarga(data *ArrWarga, n int) {
	clearScreen()
	var metode int
	fmt.Println("--- Pilih Metode Pengurutan ---")
	fmt.Println("1. Selection Sort")
	fmt.Println("2. Insertion Sort")
	fmt.Print("Pilih metode: ")
	fmt.Scan(&metode)

	if metode == 1 {
		selectionSortBerat(data, n)
		tampilkanData(*data, n)
	} else if metode == 2 {
		insertionSortBerat(data, n)
		tampilkanData(*data, n)
	} else {
		fmt.Println("Metode tidak valid! Batal mengurutkan.")
	}
}

func selectionSortBerat(data *ArrWarga, n int) {
	for i := 0; i < n-1; i++ {
		var maxIdx int = i
		for j := i + 1; j < n; j++ {
			if data[j].TotalBerat > data[maxIdx].TotalBerat {
				maxIdx = j
			}
		}
		var temp Warga = data[i]
		data[i] = data[maxIdx]
		data[maxIdx] = temp
	}
	clearScreen()
	fmt.Println("== Data diurutkan dengan Selection Sort (Berat Terbanyak) ==")
}

func insertionSortBerat(data *ArrWarga, n int) {
	for i := 1; i < n; i++ {
		var key Warga = data[i]
		var j int = i - 1
		for j >= 0 && data[j].TotalBerat < key.TotalBerat {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = key
	}
	clearScreen()
	fmt.Println("== Data diurutkan dengan Insertion Sort (Berat Terbanyak) ==")
}

func statistikMingguan(data ArrWarga, n int) {
	clearScreen()
	fmt.Println("--- Statistik Mingguan ---")
	var minggu int
	fmt.Print("Masukkan Minggu ke berapa yang ingin dilihat: ")
	fmt.Scan(&minggu)

	var totalMingguan float64 = 0
	var adaData bool = false

	fmt.Printf("\n--- Rincian Setoran Minggu ke-%d ---\n", minggu)

	for i := 0; i < n; i++ {
		for j := 0; j < data[i].JmlSetoran; j++ {
			if data[i].LogSetoran[j].MingguKe == minggu {
				fmt.Printf("- Nama: %s | Tanggal: %s | Berat: %.2f kg\n", data[i].Nama, data[i].LogSetoran[j].Tanggal, data[i].LogSetoran[j].Berat)
				totalMingguan = totalMingguan + data[i].LogSetoran[j].Berat
				adaData = true
			}
		}
	}

	if adaData == false {
		fmt.Println("Belum ada data setoran pada minggu ini.")
	}

	fmt.Println("----------------------------------------")
	fmt.Printf("Total sampah yang terkumpul pada Minggu ke-%d adalah: %.2f kg\n", minggu, totalMingguan)
}

func tampilkanData(data ArrWarga, n int) {
	clearScreen()
	fmt.Println("\n--- Data Warga ---")
	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		for i := 0; i < n; i++ {
			fmt.Printf("ID: %d | Nama: %s | Total Berat: %.2f kg\n", data[i].ID, data[i].Nama, data[i].TotalBerat)
		}
	}
}