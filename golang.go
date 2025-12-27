package main 

import "fmt" 

func main() {
	// variabel
	var ps, menu, lainnya string
	var jam, harga, total int

	for{
		fmt.Println("===== MENU RENTAL PS =====")
		fmt.Println("1. Sewa PS")
		fmt.Println("2. Daftar Harga")
		fmt.Println("--------------------------")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)

		switch menu {
	case "1":
		fmt.Println("====PS YANG TERSEDIA====")
		fmt.Println("1. Ps3")
		fmt.Println("2. Ps4")
		fmt.Println("3. Ps5")

	for{
		fmt.Print("Pilih Ps: ")
		fmt.Scan(&ps)

		// untuk cek ps
		switch ps {
		case "Ps3", "PS3", "ps3": // selain ngetik diantaranya maka tidak valid
			harga = 7000
			fmt.Println("Kamu pilih Ps3")

		case "Ps4", "PS4", "ps4":  // selain ngetik diantaranya maka tidak valid
			harga = 8000
			fmt.Println("Kamu pilih Ps4")

		case "Ps5", "PS5", "ps5":  // selain ngetik diantaranya maka tidak valid
			harga = 12000
			fmt.Println("Kamu pilih Ps5")

		default:
			fmt.Println("harap pilih Ps yang sesuai!")
			continue // jika input salah maka akan kembali ke loop pilih ps
		}
		break // jika benar maka akan keluar dari loop ps dan lanjut
	}

		//  jam
	for{
		fmt.Print("Mau berapa jam? ")
		fmt.Scan(&jam)

			if jam <= 0 {  // <= agar input jam harus lebih dari 0 
				fmt.Println("-----jam tidak boleh 0-----")
				continue //jika input salah maka akan kembali ke loop masukan jam
			}
			break // jika benar maka akan keluar dari loop jam dan lanjut
	}

		//total
		total = harga * jam
		// Struk Pembayaran
		fmt.Println("=====STRUK PEMBAYARAN=====")
		fmt.Println("Jenis Ps: ", ps)
		fmt.Println("Harga/jam: ", harga)
		fmt.Println("Lama main? ", jam, "jam")
		fmt.Println("total bayar: ", total)
		fmt.Println("--------------------------")
		fmt.Println()

		// selesai or menu
		fmt.Print("Selesai/Menu? ")
		fmt.Scan(&lainnya)

			if lainnya == "selesai" { 
				fmt.Println("Terimakasih Telah Menyewa!")
				return // program berakhir
			} else {
				continue 
			}
		
			// daftar harga 
		case "2":
			fmt.Println("===DAFTAR HARGA PS===")
			fmt.Println("1. Ps3 - 7000/jam")
			fmt.Println("2. Ps4 - 8000/jam")
			fmt.Println("3. Ps5 - 12000/jam")
		    fmt.Println("=====================")
			fmt.Println()
			continue // akan balik ke menu lagi 

		// jika ada input lain selain ngetik 1 & 2 di menu
		default:
			fmt.Println("Pilihan Tidak valid!")
			continue
		}
	}
}