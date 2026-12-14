package main

import "fmt"

func main() {
	var nama1, kategori1, tanggal1 string
	var nama2, kategori2, tanggal2 string
	var nama3, kategori3, tanggal3 string
	var jumlah1, jumlah2, jumlah3 int

	var totalData int
	var saldo int
	var pilihan int

	for pilihan != 7 {
		fmt.Println("\n==============================")
		fmt.Println("    CATATAN PENGELUARAN")
		fmt.Println("==============================")
		fmt.Println("1. Tambah Saldo")
		fmt.Println("2. Tambah Pengeluaran")
		fmt.Println("3. Tampilkan Pengeluaran")
		fmt.Println("4. Ringkasan Keuangan")
		fmt.Println("5. Cari Berdasarkan Kategori")
		fmt.Println("6. Hapus Pengeluaran")
		fmt.Println("7. Keluar")
		fmt.Println("==============================")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {

			var uang int

			for uang < 50000 {
				fmt.Print("\nMasukkan saldo awal: Rp ")
				fmt.Scan(&uang)

				if uang < 50000 {
					fmt.Println("Jumlah saldo anda kurang, Saldo minimal 50.000!")
				}
			}

			saldo += uang
			fmt.Println("Saldo berhasil ditambahkan!")

		} else if pilihan == 2 {

			if totalData >= 3 {
				fmt.Println("Catatan sudah penuh!")
			} else {
				var n, k, t, b, h string
				var j int

				fmt.Println("\n=== TAMBAH PENGELUARAN ===")

				fmt.Print("Nama pengeluaran: ")
				fmt.Scan(&n)

				fmt.Print("Kategori (Makan/Transportasi/Kuliah/Hiburan): ")
				fmt.Scan(&k)

				fmt.Print("Jumlah pengeluaran: Rp ")
				fmt.Scan(&j)

				fmt.Print("Tanggal: ")
				fmt.Scan(&t, &b, &h)
				t = t + " " + b + " " + h

				if j <= 0 {
					fmt.Println("Jumlah pengeluaran tidak valid!")
				} else if j > saldo {
					fmt.Println("Saldo tidak mencukupi!")
				} else {
					if totalData == 0 {
						nama1 = n
						kategori1 = k
						jumlah1 = j
						tanggal1 = t
					} else if totalData == 1 {
						nama2 = n
						kategori2 = k
						jumlah2 = j
						tanggal2 = t
					} else {
						nama3 = n
						kategori3 = k
						jumlah3 = j
						tanggal3 = t
					}

					totalData++
					saldo -= j

					fmt.Println("Pengeluaran berhasil dicatat!")
				}
			}

		} else if pilihan == 3 {

			fmt.Println("\n=== DAFTAR PENGELUARAN ===")

			if totalData == 0 {
				fmt.Println("Belum ada pengeluaran.")
			}
			if totalData >= 1 {
				fmt.Println("\nPengeluaran ke- 1")
				fmt.Println("Nama:", nama1)
				fmt.Println("Kategori:", kategori1)
				fmt.Println("Jumlah: Rp", jumlah1)
				fmt.Println("Tanggal:", tanggal1)
			}
			if totalData >= 2 {
				fmt.Println("\nPengeluaran ke- 2")
				fmt.Println("Nama:", nama2)
				fmt.Println("Kategori:", kategori2)
				fmt.Println("Jumlah: Rp", jumlah2)
				fmt.Println("Tanggal:", tanggal2)
			}
			if totalData >= 3 {
				fmt.Println("\nPengeluaran ke- 3")
				fmt.Println("Nama:", nama3)
				fmt.Println("Kategori:", kategori3)
				fmt.Println("Jumlah: Rp", jumlah3)
				fmt.Println("Tanggal:", tanggal3)
			}

		} else if pilihan == 4 {

			total := 0

			if totalData >= 1 {
				total += jumlah1
			}
			if totalData >= 2 {
				total += jumlah2
			}
			if totalData >= 3 {
				total += jumlah3
			}

			fmt.Println("\n=== RINGKASAN KEUANGAN ===")
			fmt.Println("Total pengeluaran: Rp", total)
			fmt.Println("Sisa saldo: Rp", saldo)

		} else if pilihan == 5 {

			var cari string
			ditemukan := false

			fmt.Print("\nMasukkan kategori: ")
			fmt.Scan(&cari)

			fmt.Println("\n=== HASIL PENCARIAN ===")

			if totalData >= 1 && kategori1 == cari {
				fmt.Println("Nama:", nama1)
				fmt.Println("Jumlah: Rp", jumlah1)
				fmt.Println("Tanggal:", tanggal1)
				ditemukan = true
			}
			if totalData >= 2 && kategori2 == cari {
				fmt.Println("Nama:", nama2)
				fmt.Println("Jumlah: Rp", jumlah2)
				fmt.Println("Tanggal:", tanggal2)
				ditemukan = true
			}
			if totalData >= 3 && kategori3 == cari {
				fmt.Println("Nama:", nama3)
				fmt.Println("Jumlah: Rp", jumlah3)
				fmt.Println("Tanggal:", tanggal3)
				ditemukan = true
			}

			if !ditemukan {
				fmt.Println("Kategori tidak ditemukan.")
			}

		} else if pilihan == 6 {

			fmt.Println("\n=== DAFTAR PENGELUARAN ===")

			if totalData == 0 {
				fmt.Println("Belum ada pengeluaran.")
			} else {
				if totalData >= 1 {
					fmt.Println("\nPengeluaran ke- 1")
					fmt.Println("Nama:", nama1)
					fmt.Println("Kategori:", kategori1)
					fmt.Println("Jumlah: Rp", jumlah1)
					fmt.Println("Tanggal:", tanggal1)
				}
				if totalData >= 2 {
					fmt.Println("\nPengeluaran ke- 2")
					fmt.Println("Nama:", nama2)
					fmt.Println("Kategori:", kategori2)
					fmt.Println("Jumlah: Rp", jumlah2)
					fmt.Println("Tanggal:", tanggal2)
				}
				if totalData >= 3 {
					fmt.Println("\nPengeluaran ke- 3")
					fmt.Println("Nama:", nama3)
					fmt.Println("Kategori:", kategori3)
					fmt.Println("Jumlah: Rp", jumlah3)
					fmt.Println("Tanggal:", tanggal3)
				}

				var nomor int

				fmt.Print("\nNomor pengeluaran yang dihapus: ")
				fmt.Scan(&nomor)

				if nomor < 1 || nomor > totalData {
					fmt.Println("Nomor tidak valid!")
				} else {

					if nomor == 1 {
						saldo += jumlah1
					} else if nomor == 2 {
						saldo += jumlah2
					} else {
						saldo += jumlah3
					}

					if nomor == 1 {
						nama1 = nama2
						kategori1 = kategori2
						jumlah1 = jumlah2
						tanggal1 = tanggal2

						nama2 = nama3
						kategori2 = kategori3
						jumlah2 = jumlah3
						tanggal2 = tanggal3
					} else if nomor == 2 {
						nama2 = nama3
						kategori2 = kategori3
						jumlah2 = jumlah3
						tanggal2 = tanggal3
					}

					totalData--

					fmt.Println("Catatan berhasil dihapus!")
				}
			}

		} else if pilihan == 7 {
			fmt.Println("Do not save what is left after spending, but spend what is left after saving")
		} else {
			fmt.Println("Pilihan tidak tersedia!")
		}
	}
}
