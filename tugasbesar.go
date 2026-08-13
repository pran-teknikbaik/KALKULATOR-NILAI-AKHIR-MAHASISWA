package main
import"fmt"
func main () {
	var tugas, uts, uas, nim, jumlahtidaklulus, jumlahlulus int
	var akhir, tertinggi, terendah float64
	var mutu string
	var lulus, lanjut, nimpertama bool
	
	lanjut = true
	nimpertama = true
	jumlahlulus = 0
	jumlahtidaklulus = 0
	tertinggi = 0
	terendah = 0
	
	fmt.Println("=== KALKULATOR NILAI AKHIR MAHASISWA ===")
	for lanjut {
		fmt.Print("masukan nim(ketik 0 untuk mengakhiri program): ")
		fmt.Scan(&nim)
		if nim == 0 {
			lanjut = false 
		} else {
			fmt.Print("masukan nilai tugas(0-100): ")
			fmt.Scan(&tugas)
			for tugas < 0 || tugas > 100 {
				fmt.Print("nilai tidak valid, masukan ulang (0-100): ")
				fmt.Scan(&tugas)
			}
			fmt.Print("masukan nilai uts(0-100): ")
			fmt.Scan(&uts)
			for uts < 0 || uts > 100 {
				fmt.Print("nilai tidak valid, masukan ulang (0-100): ")
				fmt.Scan(&uts)
			}
			fmt.Print("masukan nilai uas(0-100): ")
			fmt.Scan(&uas)
			for uas < 0 || uas > 100 {
				fmt.Print("nilai tidak valid, masukan ulang (0-100): ")
				fmt.Scan(&uas)
			}
			akhir = float64(tugas)*0.2+float64(uts)*0.3+float64(uas)*0.5
			if akhir >= 85 {
				mutu = "A"
			} else if akhir >= 75 {
				mutu = "B"
			} else if akhir >= 60 {
				mutu = "c"
			} else if akhir >= 45 {
				mutu = "D"
			} else {
				mutu = "E"
			}
			if akhir >= 40 {
				lulus = true
			} else {
				lulus = false
			}
			if uas <= 40 {
				lulus = false
			}
			fmt.Println("nilai akhir =", akhir)
			fmt.Println("nilai mutu =", mutu)
			if lulus {
				jumlahlulus = jumlahlulus + 1
			} else {
				jumlahtidaklulus = jumlahtidaklulus + 1
			}
			if nimpertama {
				tertinggi = akhir
				terendah = akhir
				nimpertama = false
			} else {
				if akhir > tertinggi {
					tertinggi = akhir
				} else if akhir < terendah {
					terendah = akhir
				}
			} 
		}
	}
	fmt.Println("====== REKAP NILAI PESERTA ======")
	fmt.Println("Jumlah Lulus       =", jumlahlulus)
	fmt.Println("Jumlah Tidak Lulus =", jumlahtidaklulus)
	fmt.Println("Nilai Tertinggi    =", tertinggi)
	fmt.Println("Nilai Terendah     =", terendah)
	fmt.Println("==================================")
}