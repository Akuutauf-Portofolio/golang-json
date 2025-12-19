package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// streaming decoder (JSON menuju string)
// sebelumnya kita berhasil melakukan konversi data json encode maupun decode dengan variabel dan data string atau []byte
// pada kenyataanya, kadang data JSON berasal dari input berupa io.Reader(File, Network, Request Body)
// kita bisa saja membaca semua datanya terlebih dahulu, lalu simpan di variabel, baru lakukan konversi dari JSON.
// namun hal ini sebenarnya tidak perlu dilakukan, karena package json memiliki fitur untuk membaca data dari stream
// tidak perlu load data, jadi kita bisa langsung membacanya dari stream (file, network, request body dalam website)

// json.Decoder
// digunakan untuk memmbuat json decoder, kita bisa menggunakan function json.NewDecoder(reader)
// reader bisa sumber data bisa dari file, network, website dan lain lain
// selanjutnya untuk membaca isi input reader dan konversikan secara langsung ke data di golang,-
// gunakan function Decode(interface{})

// membuat kode uji
func TestStreamingDecoder(t *testing.T) {
	// memuat reader (file) dari sumber menggunakan package os.Open
	reader, _ := os.Open("sample.json")

	// membaca isi input reader (file)
	// dari pada manual menyimpan nilai string json ke variabel, disarankan menggunakan stream decoder
	decoder := json.NewDecoder(reader)

	// membuat object customer baru
	customer := Customer{}

	// melakukan konversi data reader menjadi JSON (pointer)
	// function Decode mirip seperti unmarshal namun bedanya ini di file
	_ = decoder.Decode(&customer)

	// menampilkan hasil decode dari file ke object customer
	fmt.Println(customer)
}