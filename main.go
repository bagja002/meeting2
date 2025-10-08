package main

import (
	"fmt"
	"meeting1/tools"
)

// Function Tanpa Return Value
func Pembatas() {
	fmt.Println("--------------------------")

	fmt.Println("--------------------------")
}

func main() {

	tools.PembatasText("Tevntang Array")
	//Cara Pertama Untuk Instalasi Array
	var Arr [3]string
	Arr[0] = "Pisang"
	Arr[1] = "Pepaya"
	Arr[2] = "Melon"
	//Untuk Cara Vertikal
	mobil := []string{
		"Totoya",
		"nisan",
		"mistubits",
		"ferari",
		"Bugati",
		"Lambo",
		"Mazda",
	}
	//untuk Cara Horizontal
	motor := []string{"honda", "Yamaha", "Kawasai"}
	fmt.Println("Nilai Array", Arr)
	fmt.Println("Nilai Array", mobil)
	fmt.Println("Nilai Array", motor)

	//Mengambil Nilai Dari Arrray
	fmt.Println("Andi Membeli Mobil", mobil[0])
	jumlah := len(mobil)
	fmt.Println("Jumlah dari Array Mobil Yaitu", jumlah)

	//Menganti Nilai dari array
	mobil[0] = "Porche"
	fmt.Println("Andi Membeli Mobil", mobil[0])

	tools.PembatasText("Tentan Slice")
	// low:high
	slice1 := mobil[2:4]
	fmt.Println("Slice 1", slice1)
	//
	slice2 := mobil[:4]
	fmt.Println("Slice 1", slice2)
	//
	slice3 := mobil[2:]
	fmt.Println("Slice 1", slice3)

	mahasiswa := []string{}

	//Menambah data Slice
	mahasiswa = append(mahasiswa, "Rendi")
	mahasiswa = append(mahasiswa, "Rendi")
	mahasiswa = append(mahasiswa, "Rendi")
	mahasiswa = append(mahasiswa, "Rendi")
	mahasiswa = append(mahasiswa, "Rendi")
	mahasiswa = append(mahasiswa, "Rendi")
	fmt.Println(mahasiswa)

	tools.PembatasText("Tentang Map")

	var ayam map[string]int
	ayam = map[string]int{}

	ayam["Januari"] = 30
	ayam["February"] = 40
	ayam["maret"] = 50

	fmt.Println(ayam)
	fmt.Println("Panen Ayam Di Bulan Januari Yaitu ", ayam["Januari"])

	delete(ayam, "Januari")
	fmt.Println(ayam)

	tools.PembatasText("Tentang Struck")

	type Hobi struct {
		NamaHobi    string
		JamMainHobi string
	}
	//Instaliasi Awal dari Struck

	//Di pakai untuk menaro data dari database, ketika mengambil data akan di disimoan ke dalam struck
	//Kalo pakai ORM Struck ini dia mewakilkan sebagai table
	type Mahasiswa struct {
		Nama     string
		Nim      string
		NoTelpon int
		StatusDo bool
		Domisili string
		Hobis    []Hobi //Konfigurasi Awal nya -> Meeting 4
	}

	//Buat Variable
	var Mahasiswa1 Mahasiswa

	//Rata rata Di gunakan Untuk Edit Data
	Mahasiswa1.Nama = "Bagja"
	Mahasiswa1.Nim = "12312312"
	Mahasiswa1.NoTelpon = 42423423
	Mahasiswa1.StatusDo = false

	//Mengmbil data di database berdaasra id
	//edit data
	//Save To

	var Hobies []Hobi
	var hobi1 Hobi
	hobi1.NamaHobi = "Basket"
	hobi1.JamMainHobi = "3"
	var hobi2 Hobi
	hobi2.NamaHobi = "Voli"
	hobi2.JamMainHobi = "4"
	Hobies = append(Hobies, hobi1)
	Hobies = append(Hobies, hobi2)

	Mahasiswa1.Hobis = Hobies

	//Mengmabil datanya
	fmt.Println(Mahasiswa1)
	fmt.Println("Mengambil Data Mahasiswa 1", Mahasiswa1.Nama)

	var kelasMahasiswa []Mahasiswa

	//Studi Casenta Saya bikin Create Menggunakan Seperti ini carata di kombinasikan dengan Map
	Mahasiswa2 := Mahasiswa{
		Nama:     "",
		Nim:      "312312312",
		NoTelpon: 312312312,
		StatusDo: false,
		Domisili: "Kotabumi",
	}

	kelasMahasiswa = append(kelasMahasiswa, Mahasiswa2, Mahasiswa1)
	fmt.Println("Kelas Mahasiswa yaitu Adalah", kelasMahasiswa)

	tools.PembatasText("Tentang Pointer")
	//Pointer
	var Alamat1 string
	Alamat1 = "Jakarta"
	Alamat2 := Alamat1
	Alamat1 = "Palembang"

	fmt.Println("Alamat 1  Orisinil", Alamat1)
	fmt.Println("Alamat 2  Orisinil", Alamat2)

	//Penggunaan Pointer
	var Alamat4 string
	Alamat4 = "Amerika"

	Alamat5 := &Alamat4
	Alamat4 = "Australia"
	fmt.Println("Alamat 4 Orisinil", Alamat4)
	fmt.Println("Alamat 5  Orisinil", *Alamat5)

	tools.PembatasText("MultiReturn Fungtion")
	//Return 1
	hasilPerkalian := tools.Perkalian(4, 6)

	//Return 2 Variable
	var luas, keliling = tools.LuasDanHasil(7)
	fmt.Println("Luas", luas, "Keliling", keliling)
	//Kalau dia Me return 2

	fmt.Println(hasilPerkalian)

	//Ini adalah Tambahan Dari Kodingan Saya
}
