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

		fmt.Println("\n========== MENU UTAMA ==========")
		fmt.Println("1. Kelola Pesanan")
		fmt.Println("2. Pembayaran")
		fmt.Println("3. Laporan & Keluar")

		var pilih int
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		// ================= MENU 1: KELOLA PESANAN =================

		if pilih == 1 {

			fmt.Println("\n====== KELOLA PESANAN ======")
			fmt.Println("1. Tambah Pesanan")
			fmt.Println("2. Lihat Pesanan")
			fmt.Println("3. Cari Pesanan")
			fmt.Println("4. Ubah Status")

			var sub int
			fmt.Print("Pilih aksi: ")
			fmt.Scan(&sub)

			// TAMBAH PESANAN

			if sub == 1 {

				if jumlah < 100 {

					id[jumlah] = idBerikut

					fmt.Print("Nama pelanggan: ")
					fmt.Scan(&nama[jumlah])

					fmt.Print("Berat cucian (kg): ")
					fmt.Scan(&berat[jumlah])

					total[jumlah] = berat[jumlah] * harga
					status[jumlah] = 'P'
					lunas[jumlah] = false

					fmt.Println("\nPesanan berhasil ditambahkan!")
					fmt.Println("ID Pesanan :", id[jumlah])
					fmt.Println("Total      : Rp", total[jumlah])
					fmt.Println("Status     : Diproses")
					fmt.Println("Pembayaran : Belum Lunas")

					jumlah++
					idBerikut++

				} else {
					fmt.Println("Kapasitas pesanan penuh.")
				}

			// LIHAT PESANAN

			} else if sub == 2 {

				if jumlah == 0 {
					fmt.Println("Belum ada pesanan.")
				} else {

					for i := 0; i < jumlah; i++ {

						fmt.Println("\n----------------------")
						fmt.Println("ID     :", id[i])
						fmt.Println("Nama   :", nama[i])
						fmt.Println("Berat  :", berat[i], "kg")
						fmt.Println("Total  : Rp", total[i])

						if status[i] == 'P' {
							fmt.Println("Status : Diproses")
						} else if status[i] == 'S' {
							fmt.Println("Status : Selesai")
						} else {
							fmt.Println("Status : Diambil")
						}

						if lunas[i] {
							fmt.Println("Pembayaran : Lunas")
						} else {
							fmt.Println("Pembayaran : Belum Lunas")
						}
					}
				}

			// CARI PESANAN

			} else if sub == 3 {

				var cari string
				ketemu := false

				fmt.Print("Masukkan nama pelanggan: ")
				fmt.Scan(&cari)

				for i := 0; i < jumlah; i++ {

					if nama[i] == cari {

						ketemu = true

						fmt.Println("\nID     :", id[i])
						fmt.Println("Nama   :", nama[i])
						fmt.Println("Berat  :", berat[i], "kg")
						fmt.Println("Total  : Rp", total[i])
					}
				}

				if ketemu == false {
					fmt.Println("Pesanan tidak ditemukan.")
				}

			// UBAH STATUS

			} else if sub == 4 {

				var cariID int
				ketemu := false

				fmt.Print("Masukkan ID pesanan: ")
				fmt.Scan(&cariID)

				for i := 0; i < jumlah; i++ {

					if id[i] == cariID {

						ketemu = true

						fmt.Println("1. Diproses")
						fmt.Println("2. Selesai")
						fmt.Println("3. Diambil")

						var s int
						fmt.Print("Pilih status: ")
						fmt.Scan(&s)

						if s == 1 {

							status[i] = 'P'
							fmt.Println("Status menjadi Diproses.")

						} else if s == 2 {

							status[i] = 'S'
							fmt.Println("Status menjadi Selesai.")

						} else if s == 3 {

							if lunas[i] == true && status[i] == 'S' {

								status[i] = 'A'
								fmt.Println("Pesanan berhasil diambil.")

							} else {
								fmt.Println("Pesanan harus lunas dan selesai.")
							}

						} else {
							fmt.Println("Pilihan status tidak tersedia.")
						}
					}
				}

				if ketemu == false {
					fmt.Println("ID pesanan tidak ditemukan.")
				}

			} else {
				fmt.Println("Pilihan tidak tersedia.")
			}

		// ================= MENU 2: PEMBAYARAN =================

		} else if pilih == 2 {

			var cariID int
			ketemu := false

			fmt.Println("\n========== PEMBAYARAN ==========")
			fmt.Print("Masukkan ID pesanan: ")
			fmt.Scan(&cariID)

			for i := 0; i < jumlah; i++ {

				if id[i] == cariID {

					ketemu = true

					if lunas[i] == false {

						fmt.Println("Total tagihan: Rp", total[i])

						var uang float64
						fmt.Print("Masukkan uang pembayaran: Rp")
						fmt.Scan(&uang)

						for uang < total[i] {

							fmt.Println("Uang masih kurang!")
							fmt.Print("Masukkan uang kembali: Rp")
							fmt.Scan(&uang)
						}

						fmt.Println("Kembalian: Rp", uang-total[i])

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

		// ================= MENU 3: LAPORAN & KELUAR =================

		} else if pilih == 3 {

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

			fmt.Println("\n========== LAPORAN LAUNDRY ==========")
			fmt.Println("Jumlah pesanan :", jumlah)
			fmt.Println("Pendapatan     : Rp", pendapatan)
			fmt.Println("Piutang        : Rp", piutang)
			fmt.Println("Total berat    :", totalBerat, "kg")

			fmt.Println("\n1. Kembali ke Menu")
			fmt.Println("2. Keluar")

			var keluar int
			fmt.Print("Pilih: ")
			fmt.Scan(&keluar)

			if keluar == 2 {

				fmt.Println("Terima kasih telah menggunakan aplikasi.")
				jalan = false

			} else if keluar == 1 {

				fmt.Println("Kembali ke menu utama.")

			} else {
				fmt.Println("Pilihan tidak tersedia.")
			}

		} else {

			fmt.Println("Pilihan tidak tersedia. Silakan coba lagi.")

		}
	}
}