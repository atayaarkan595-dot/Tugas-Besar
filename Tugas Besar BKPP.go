
package main

import "fmt"

type Menu struct {
    Nama  string
    Harga int
}

func main() {
    // Daftar menu makanan dan minuman
    menu := []Menu{
        {"Nasi Goreng", 20000},
        {"Mie Goreng", 18000},
        {"Ayam Goreng", 22000},
        {"Es Teh", 5000},
        {"Jus Jeruk", 10000},
        {"Paket Hemat (Nasi Goreng + Es Teh)", 22000},
        {"Paket Kenyang (Ayam Goreng + Jus Jeruk)", 28000},
        {"Paket Berdua (2 Mie Goreng + 2 Es Teh)", 40000},
    }

    var rekap []string
    pendapatan := 0

    fmt.Println("APLIKASI PEMESANAN MAKANAN DAN MINUMAN")

    for {
        var nama string
        fmt.Print("\nNama pelanggan: ")
        fmt.Scanln(&nama)

        jumlah := make([]int, len(menu))
        subtotal := 0

        // Menampilkan menu
        fmt.Println("\n=============== DAFTAR MENU ===============")
        for i, m := range menu {
            fmt.Printf("%d. %-42s Rp%d\n", i+1, m.Nama, m.Harga)
        }

        fmt.Println("0. Selesai memesan")
        fmt.Println("Diskon: 5% mulai Rp50000, 10% mulai Rp100000")

        // Memilih menu
        for {
            var pilihan, porsi int

            fmt.Print("Pilih menu: ")
            fmt.Scanln(&pilihan)

            if pilihan == 0 {
                break
            }

            if pilihan < 1 || pilihan > len(menu) {
                fmt.Println("Pilihan tidak tersedia!")
                continue
            }

            fmt.Print("Jumlah: ")
            fmt.Scanln(&porsi)

            if porsi < 1 || porsi > 100 {
                fmt.Println("Jumlah harus 1 sampai 100!")
                continue
            }

            jumlah[pilihan-1] += porsi
            subtotal += menu[pilihan-1].Harga * porsi
        }

        // Menghitung diskon
        diskon := 0

        if subtotal >= 100000 {
            diskon = subtotal * 10 / 100
        } else if subtotal >= 50000 {
            diskon = subtotal * 5 / 100
        }

        // Menghitung pajak dan total
        pajak := (subtotal - diskon) * 10 / 100
        total := subtotal - diskon + pajak

        // Menampilkan struk
        fmt.Println("\n------------------ STRUK ------------------")
        fmt.Println("Pelanggan:", nama)

        for i, porsi := range jumlah {
            if porsi > 0 {
                fmt.Printf("%s\n", menu[i].Nama)
                fmt.Printf("   %d x Rp%d = Rp%d\n",
                    porsi, menu[i].Harga, porsi*menu[i].Harga)
            }
        }

        fmt.Println("-------------------------------------------")
        fmt.Println("Subtotal    : Rp", subtotal)
        fmt.Println("Diskon      : Rp", diskon)
        fmt.Println("Pajak (10%) : Rp", pajak)
        fmt.Println("TOTAL BAYAR : Rp", total)

        // Menyimpan rekap pelanggan
        rekap = append(rekap, fmt.Sprintf("%s: Rp%d", nama, total))
        pendapatan += total

        var jawab string
        fmt.Print("\nAda pelanggan lagi? (y/n): ")
        fmt.Scanln(&jawab)

        if jawab != "y" && jawab != "Y" {
            break
        }
    }

    // Menampilkan rekap akhir
    fmt.Println("\n============= REKAP PESANAN =============")

    for i, data := range rekap {
        fmt.Printf("%d. %s\n", i+1, data)
    }

    fmt.Println("Total pendapatan: Rp", pendapatan)
}
