package main

import "fmt"

func main() {

	// ================= DATA PESANAN =================

	var id [100]int
	var nama [100]string
	var berat [100]float64
	var total [100]float64
	var lunas [100]bool
	var status [100]rune

	jumlah := 0
	idBerikut := 1
	jalan := true

	harga := 5000.0

	fmt.Println("==============================")
	fmt.Println("   APLIKASI LAUNDRY SEDERHANA")
	fmt.Println("==============================")
	fmt.Println("Harga laundry: Rp5.000/kg")

	// ================= MENU UTAMA =================

	for jalan {

		fmt.Println("\n========== MENU ==========")
		fmt.Println("1. Tambah Pesanan")
		fmt.Println("2. Lihat Daftar Pesanan")
		fmt.Println("3. Ubah Status Pesanan")
		fmt.Println("4. Pembayaran")
		fmt.Println("5. Cari Pesanan")
		fmt.Println("6. Laporan")
		fmt.Println("7. Keluar")

		var pilih int
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		// ================= PILIH MENU =================

		if pilih == 1 {

			// TAMBAH PESANAN

			if jumlah < 100 {

				fmt.Println("\n=== TAMBAH PESANAN ===")

				id[jumlah] = idBerikut

				fmt.Print("Nama pelanggan: ")
				fmt.Scan(&nama[jumlah])

				fmt.Print("Berat cucian (kg): ")
				fmt.Scan(&berat[jumlah])

				total[jumlah] = berat[jumlah] * harga

				lunas[jumlah] = false
				status[jumlah] = 'P'

				fmt.Println("\nPesanan berhasil ditambahkan!")
				fmt.Println("ID Pesanan :", id[jumlah])
				fmt.Println("Nama       :", nama[jumlah])
				fmt.Println("Berat      :", berat[jumlah], "kg")
				fmt.Printf("Total      : Rp%.2f\n", total[jumlah])
				fmt.Println("Status     : Diproses")
				fmt.Println("Pembayaran : Belum Lunas")

				jumlah++
				idBerikut++

			} else {
				fmt.Println("Kapasitas pesanan sudah penuh.")
			}

		} else if pilih == 2 {

			// MENAMPILKAN DAFTAR PESANAN

			fmt.Println("\n=== DAFTAR PESANAN ===")

			if jumlah == 0 {
				fmt.Println("Belum ada pesanan.")
			} else {

				for i := 0; i < jumlah; i++ {

					fmt.Println("----------------------")
					fmt.Println("ID       :", id[i])
					fmt.Println("Nama     :", nama[i])
					fmt.Println("Berat    :", berat[i], "kg")
					fmt.Printf("Total    : Rp%.2f\n", total[i])

					if status[i] == 'P' {
						fmt.Println("Status   : Diproses")
					} else if status[i] == 'S' {
						fmt.Println("Status   : Selesai")
					} else {
						fmt.Println("Status   : Diambil")
					}

					if lunas[i] == true {
						fmt.Println("Pembayaran: Lunas")
					} else {
						fmt.Println("Pembayaran: Belum Lunas")
					}
				}
			}

		} else if pilih == 3 {

			// MENGUBAH STATUS PESANAN

			fmt.Println("\n=== UBAH STATUS PESANAN ===")

			var cariID int
			fmt.Print("Masukkan ID pesanan: ")
			fmt.Scan(&cariID)

			ketemu := false

			for i := 0; i < jumlah; i++ {

				if id[i] == cariID {

					ketemu = true

					fmt.Println("1. Diproses")
					fmt.Println("2. Selesai")
					fmt.Println("3. Diambil")

					var pilihStatus int
					fmt.Print("Pilih status baru: ")
					fmt.Scan(&pilihStatus)

					if pilihStatus == 1 {
						status[i] = 'P'
						fmt.Println("Status menjadi Diproses.")

					} else if pilihStatus == 2 {
						status[i] = 'S'
						fmt.Println("Status menjadi Selesai.")

					} else if pilihStatus == 3 {

						// NESTED IF

						if lunas[i] == true {

							if status[i] == 'S' {
								status[i] = 'A'
								fmt.Println("Pesanan berhasil diambil.")
							} else {
								fmt.Println("Pesanan harus selesai terlebih dahulu.")
							}

						} else {
							fmt.Println("Pesanan belum dibayar!")
						}

					} else {
						fmt.Println("Pilihan status tidak valid.")
					}
				}
			}

			if ketemu == false {
				fmt.Println("ID pesanan tidak ditemukan.")
			}

		} else if pilih == 4 {

			// PEMBAYARAN

			fmt.Println("\n=== PEMBAYARAN ===")

			var cariID int
			fmt.Print("Masukkan ID pesanan: ")
			fmt.Scan(&cariID)

			ketemu := false

			for i := 0; i < jumlah; i++ {

				if id[i] == cariID {

					ketemu = true

					if lunas[i] == false {

						fmt.Printf("Total tagihan: Rp%.2f\n", total[i])

						var uang float64
						fmt.Print("Uang pembayaran: Rp")
						fmt.Scan(&uang)

						for uang < total[i] {
							fmt.Println("Uang masih kurang!")
							fmt.Print("Masukkan uang kembali: Rp")
							fmt.Scan(&uang)
						}

						fmt.Printf("Kembalian: Rp%.2f\n", uang-total[i])

						lunas[i] = true

						fmt.Println("Pembayaran berhasil!")
						fmt.Println("Status pembayaran: Lunas")

					} else {
						fmt.Println("Pesanan sudah lunas.")
					}
				}
			}

			if ketemu == false {
				fmt.Println("ID pesanan tidak ditemukan.")
			}

		} else if pilih == 5 {

			// MENCARI PESANAN

			fmt.Println("\n=== CARI PESANAN ===")

			var cariNama string
			fmt.Print("Masukkan nama pelanggan: ")
			fmt.Scan(&cariNama)

			ketemu := false

			for i := 0; i < jumlah; i++ {

				if nama[i] == cariNama {

					ketemu = true

					fmt.Println("----------------------")
					fmt.Println("ID    :", id[i])
					fmt.Println("Nama  :", nama[i])
					fmt.Println("Berat :", berat[i], "kg")
					fmt.Printf("Total : Rp%.2f\n", total[i])
				}
			}

			if ketemu == false {
				fmt.Println("Pesanan tidak ditemukan.")
			}

		} else if pilih == 6 {

			// LAPORAN

			fmt.Println("\n=== LAPORAN LAUNDRY ===")

			var pendapatan float64
			var piutang float64
			var totalBerat float64

			for i := 0; i < jumlah; i++ {

				if lunas[i] == true {
					pendapatan = pendapatan + total[i]
				} else {
					piutang = piutang + total[i]
				}

				totalBerat = totalBerat + berat[i]
			}

			fmt.Println("Jumlah pesanan :", jumlah)

			fmt.Printf("Pendapatan     : Rp%.2f\n", pendapatan)
			fmt.Printf("Belum dibayar  : Rp%.2f\n", piutang)
			fmt.Printf("Total berat    : %.2f kg\n", totalBerat)

			if jumlah > 0 {
				fmt.Printf("Rata-rata berat: %.2f kg\n",
					totalBerat/float64(jumlah))
			}

			// NESTED LOOP
			// Menghitung pesanan berdasarkan status

			fmt.Println("\nJumlah berdasarkan status:")

			kodeStatus := [3]rune{'P', 'S', 'A'}
			namaStatus := [3]string{"Diproses", "Selesai", "Diambil"}

			for i := 0; i < 3; i++ {

				hitung := 0

				for j := 0; j < jumlah; j++ {

					if status[j] == kodeStatus[i] {
						hitung++
					}
				}

				fmt.Println(namaStatus[i], ":", hitung)
			}

		} else if pilih == 7 {

			fmt.Println("Terima kasih telah menggunakan aplikasi.")

			jalan = false

		} else {

			fmt.Println("Pilihan tidak tersedia. Silakan coba lagi.")

		}
	}
}