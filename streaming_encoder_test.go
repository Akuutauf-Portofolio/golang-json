package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// streaming encoder (string menuju JSON)
// selain decoder, package json juga mendukung membuat encoder yang bisa digunakan untuk menulis langsung JSON nya ke io.Writer
// dengan begitu, kita tidak perlu menyimpan JSON datanya terlebih dahulu ke dalam variabel string atau []byte,-
// kita bisa langsung tulis ke io.Writer

// json.Encoder
// untuk membuat encoder, kita bisa menggunakan function json.NewEncoder(writer)
// dan untuk menulis data sebagai JSON langsung ke writer, kita bisa gunakan function Encode(interface{})
// contoh writer adalah : file

// membuat kode uji
func TestStreamingEncoder(t *testing.T) {
	// membuat writer baru (tujuan)
	// membuat file baru / menulis (ke file secara langsung) dengan dengan package os.Create
	writer, _ := os.Create("simple_output.json")

	// membaca streaming encode dari file
	encoder := json.NewEncoder(writer)

	// membuat object customer baru 
	customer := Customer{
		FirstName: "Taufik",
		Lastname: "Hidayat",
		Age: 20,
		Married: true,
	}

	// melakukan encoder dengan ignore error
	// tidak perlu melakukan konversi ke json
	// ketika kode ini dijalankan, akan menulis file json sesuai dengan isi object customer
	// namun ketika tidak ada file dengan nama yang sama, maka akan dibuatkan file baru
	_ = encoder.Encode(customer)

	// menampilkan hasil decode dari file ke object customer
	fmt.Println(customer)
}