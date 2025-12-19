package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"testing"
)

// decode JSON
// function json.Unmarshal(byte[], interface{}) : untuk melakukan konversi dari JSON ke tipe data di golang (decode)
// dimana parameter byte[] adalah data JSON yang ingin dikonversi (decode), sedangkan-
// interface{} adalah tempat menyimpan hasil konversi, biasa berupa pointer

// membuat kode uji konversi (decode) JSON ke data primitive golang
func TestDecodeFromJSON(t *testing.T) {
	// membuat data json sebelumnya
	jsonString := `{"FirstName":"Muhammad","MiddleName":"Ilham","Lastname":"Nurizky","Age":17,"Married":false}`

	// mengkonversi json ke dalam bentuk bytes[]
	jsonBytes := []byte(jsonString)

	// membuat object customer kosong, yang digunakan sebagai tempat menyimpan data JSON yang sudah di decode
	customer := Customer{}

	// melakukan decode
	// object customer perlu dilakukan pointer, agar data yang awal (customer kosong) di ubah, bukan di duplikasi dengan customer baru
	// return value dari function json.Unmarshal adalah error
	err := json.Unmarshal(jsonBytes, &customer)

	// mengecek error
	if err != nil {
		panic(err)
	}

	// menampilkan hasil decode ke terminal
	fmt.Println(customer)
}