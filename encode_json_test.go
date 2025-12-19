package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"testing"
)

// pengenalan json
// JSON adalah singkatan dari javscript object notation, merupakan struktur format data yang bentuknya-
// seperti object di javascript
// JSON merupakan struktur format data yang paling banyak digunakan saat kita membuat RESTful API
// dokumentasi JSON : https://www.json.org/json-en.html

// package JSON
// golang sudah menyediakan package json, dimana kita bisa menggunakan package ini untuk melakukan konversi-
// data ke JSON (encode) atau sebaliknya (decode)
// dokumentasi : https://pkg.go.dev/encoding/json

// encode json
// golang telah menyediakan function untuk melakukan konversi data ke JSON, yaitu menggunakan function-
// json.Marshal(interface{}), dimana nilai interface disini bebas kita isikan data dengan tipe data apapun

// membuat function log json (untuk mengkonversi data ke bentuk json)
func logJson(data interface{}) {
	// melakukan konversi dari data parameter interface
	byte, err := json.Marshal(data) // mengembalikan 2 return value (byte string, dan error)

	// mengecek jika terjadi error saat encode ke json
	if err != nil {
		panic(err)
	}

	// jika tidak ada error tampilkan hasil encode json ke terminal
	fmt.Println(string(byte)) // melakukan konversi ke string agar bisa di baca
}

// membuat kode uji
func TestEncode(t *testing.T) {
	// memanggil function encode json
	logJson("Eko") // string
	logJson(1) // number
	logJson(true) // boolean
	logJson([]string{"Taufik", "Hidayat"}) // slice string / array
}
