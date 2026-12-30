package main

import "fmt"

func bacaTeks() string {
	var teks string
	_, err := fmt.Scan(&teks)
	if err != nil {

		panic("input berakhir")
	}
	return teks
}

func bacaAngka() int {
	for {
		teks := bacaTeks()
		angka := 0
		valid := true
		for i := 0; i < len(teks); i++ {
			if teks[i] < '0' || teks[i] > '9' {
				valid = false
				break
			}
			angka = angka*10 + int(teks[i]-'0')
		}
		if valid {
			return angka
		}
		fmt.Print("Input harus berupa angka bulat positif. Masukkan kembali: ")
	}
}

func kecil(s string) string {
	hasil := []byte(s)
	for i := 0; i < len(hasil); i++ {
		if hasil[i] >= 'A' && hasil[i] <= 'Z' {
			hasil[i] += 32
		}
	}
	return string(hasil)
}

func kapital(s string) string {
	hasil := []byte(kecil(s))
	if len(hasil) > 0 && hasil[0] >= 'a' && hasil[0] <= 'z' {
		hasil[0] -= 32
	}
	return string(hasil)
}

func rupiah(nilai float64) string {
	teks := fmt.Sprintf("%d", int64(nilai+0.5))
	hasil := ""
	for i := 0; i < len(teks); i++ {
		if i > 0 && (len(teks)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(teks[i])
	}
	return "Rp" + hasil
}

func main() {

	var destinasi string
	var pilihMakan, pilihTourGuide, pilihDokumentasi string
	var ulangPemesanan string

	var jumlahPeserta, jumlahMalam int

	var hargaTransportasi, hargaAkomodasi float64
	var hargaMakan, hargaTourGuide, hargaDokumentasi float64

	var biayaTransportasi, biayaAkomodasi float64
	var biayaMakan, biayaTourGuide, biayaDokumentasi float64

	var subtotal, diskon, pendapatan float64
	var persentaseDiskon float64

	var biayaLangsung, keuntunganKotor float64
	var biayaOperasional, keuntunganBersih float64

	fmt.Println("==============================================")
	fmt.Println("       APLIKASI PEMESANAN PAKET WISATA")
	fmt.Println("==============================================")

	fmt.Println("DAFTAR HARGA TRANSPORTASI")
	fmt.Println("Bandung     : Rp100.000/orang")
	fmt.Println("Yogyakarta  : Rp250.000/orang")
	fmt.Println("Bali        : Rp400.000/orang")

	fmt.Println("DAFTAR HARGA AKOMODASI")
	fmt.Println("Bandung     : Rp150.000/orang/malam")
	fmt.Println("Yogyakarta  : Rp200.000/orang/malam")
	fmt.Println("Bali        : Rp300.000/orang/malam")

	fmt.Println("DAFTAR HARGA FASILITAS TAMBAHAN")
	fmt.Println("Makan        : Rp50.000/orang")
	fmt.Println("Tour Guide   : Rp30.000/orang")
	fmt.Println("Dokumentasi  : Rp20.000/orang")

	fmt.Println("DAFTAR DISKON ROMBONGAN")
	fmt.Println("1 - 9 peserta       : 0%")
	fmt.Println("10 - 19 peserta     : 5%")
	fmt.Println("20 - 29 peserta     : 10%")
	fmt.Println("30 peserta ke atas  : 15%")

	ulangPemesanan = "ya"

	for ulangPemesanan == "ya" {

		fmt.Println("==============================================")
		fmt.Println("               INPUT PEMESANAN")
		fmt.Println("==============================================")

		fmt.Print("Masukkan destinasi (Bandung/Yogyakarta/Bali): ")
		destinasi = kapital(bacaTeks())

		for destinasi != "Bandung" && destinasi != "Yogyakarta" && destinasi != "Bali" {
			fmt.Print("Destinasi tidak tersedia. Masukkan kembali: ")
			destinasi = kapital(bacaTeks())
		}

		fmt.Print("Masukkan jumlah peserta: ")
		jumlahPeserta = bacaAngka()

		for jumlahPeserta <= 0 {
			fmt.Print("Jumlah peserta harus lebih dari 0: ")
			jumlahPeserta = bacaAngka()
		}

		fmt.Print("Masukkan jumlah malam: ")
		jumlahMalam = bacaAngka()

		for jumlahMalam <= 0 {
			fmt.Print("Jumlah malam harus lebih dari 0: ")
			jumlahMalam = bacaAngka()
		}

		if destinasi == "Bandung" {
			hargaTransportasi = 100000
			hargaAkomodasi = 150000
		} else if destinasi == "Yogyakarta" {
			hargaTransportasi = 250000
			hargaAkomodasi = 200000
		} else {
			hargaTransportasi = 400000
			hargaAkomodasi = 300000
		}

		hargaMakan = 50000
		hargaTourGuide = 30000
		hargaDokumentasi = 20000

		fmt.Print("Apakah ingin menambahkan fasilitas Makan? (ya/tidak): ")
		pilihMakan = kecil(bacaTeks())

		for pilihMakan != "ya" && pilihMakan != "tidak" {
			fmt.Print("Input tidak valid. Masukkan ya atau tidak: ")
			pilihMakan = kecil(bacaTeks())
		}

		fmt.Print("Apakah ingin menambahkan fasilitas Tour Guide? (ya/tidak): ")
		pilihTourGuide = kecil(bacaTeks())

		for pilihTourGuide != "ya" && pilihTourGuide != "tidak" {
			fmt.Print("Input tidak valid. Masukkan ya atau tidak: ")
			pilihTourGuide = kecil(bacaTeks())
		}

		fmt.Print("Apakah ingin menambahkan fasilitas Dokumentasi? (ya/tidak): ")
		pilihDokumentasi = kecil(bacaTeks())

		for pilihDokumentasi != "ya" && pilihDokumentasi != "tidak" {
			fmt.Print("Input tidak valid. Masukkan ya atau tidak: ")
			pilihDokumentasi = kecil(bacaTeks())
		}

		biayaTransportasi = float64(jumlahPeserta) * hargaTransportasi

		biayaAkomodasi = float64(jumlahPeserta) * float64(jumlahMalam) * hargaAkomodasi

		biayaMakan = 0
		biayaTourGuide = 0
		biayaDokumentasi = 0

		if pilihMakan == "ya" {
			biayaMakan = float64(jumlahPeserta) * hargaMakan
		}

		if pilihTourGuide == "ya" {
			biayaTourGuide = float64(jumlahPeserta) * hargaTourGuide
		}

		if pilihDokumentasi == "ya" {
			biayaDokumentasi = float64(jumlahPeserta) * hargaDokumentasi
		}

		subtotal = biayaTransportasi + biayaAkomodasi + biayaMakan + biayaTourGuide + biayaDokumentasi

		if jumlahPeserta >= 30 {
			persentaseDiskon = 0.15
		} else if jumlahPeserta >= 20 {
			persentaseDiskon = 0.10
		} else if jumlahPeserta >= 10 {
			persentaseDiskon = 0.05
		} else {
			persentaseDiskon = 0
		}

		diskon = subtotal * persentaseDiskon

		pendapatan = subtotal - diskon

		biayaLangsung = pendapatan * 0.85

		keuntunganKotor = pendapatan - biayaLangsung

		biayaOperasional = pendapatan * 0.05

		keuntunganBersih = keuntunganKotor - biayaOperasional

		fmt.Println("==============================================")
		fmt.Println("               RINCIAN PEMESANAN")
		fmt.Println("==============================================")

		fmt.Println("Destinasi:", destinasi)
		fmt.Println("Jumlah peserta:", jumlahPeserta)
		fmt.Println("Jumlah malam:", jumlahMalam)

		fmt.Println("Harga transportasi per orang:", rupiah(hargaTransportasi))
		fmt.Println("Harga akomodasi per orang/malam:", rupiah(hargaAkomodasi))

		fmt.Println("Biaya transportasi:", rupiah(biayaTransportasi))
		fmt.Println("Biaya akomodasi:", rupiah(biayaAkomodasi))
		fmt.Println("Biaya fasilitas makan:", rupiah(biayaMakan))
		fmt.Println("Biaya fasilitas tour guide:", rupiah(biayaTourGuide))
		fmt.Println("Biaya fasilitas dokumentasi:", rupiah(biayaDokumentasi))

		fmt.Println("----------------------------------------------")
		fmt.Println("Subtotal harga:", rupiah(subtotal))
		fmt.Printf("Persentase diskon: %.0f%%\n", persentaseDiskon*100)
		fmt.Println("Jumlah diskon:", rupiah(diskon))
		fmt.Println("Total pembayaran pelanggan:", rupiah(pendapatan))

		fmt.Println("----------------------------------------------")
		fmt.Println("PERHITUNGAN KEUNTUNGAN")
		fmt.Println("Estimasi biaya langsung (85%):", rupiah(biayaLangsung))
		fmt.Println("Keuntungan kotor:", rupiah(keuntunganKotor))
		fmt.Println("Estimasi biaya operasional (5%):", rupiah(biayaOperasional))
		fmt.Println("Keuntungan bersih:", rupiah(keuntunganBersih))

		fmt.Println("==============================================")

		fmt.Print("Apakah ingin melakukan pemesanan lagi? (ya/tidak): ")
		ulangPemesanan = kecil(bacaTeks())

		for ulangPemesanan != "ya" && ulangPemesanan != "tidak" {
			fmt.Print("Input tidak valid. Masukkan ya atau tidak: ")
			ulangPemesanan = kecil(bacaTeks())
		}

	}

	fmt.Println("Terima kasih telah menggunakan aplikasi pemesanan paket wisata.")
}
