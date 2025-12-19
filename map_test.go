package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"testing"
)

// map
// saat menggunakan json, terkadang ada kasus dimana data JSON nya dynamic
// artinya atribut nya tidak menentu, bisa bertambah, berkurang dan tidak tetap
// sehingga, dalam hal ini jika kita menggunakan struct maka akan menyulitkan, karena-
// pada struct, kita harus menentukan semua atributnya
// sehingga solusinya kita bisa menggunakan tipe data map[string]interface{}
// maka secara otomatis, atribut akan menjadi "key" di map, dan value json menjadi value (interface) di map (tidak bisa melakukan json tag lagi)
// namun karena value berupa interface{}, maka kita harus lakukan konversi secara manual jika ingin mengambil valuenya
// dan tipe data map tidak mendukung JSON lagi

// membuat kode uji untuk json tag (encode)
func TestMapencode(t *testing.T) {
	// membuat map baru
	product := map[string]interface{} {
		"id": "P001",
		"name": "Iphone 17 Promag",
		"price": "30000000",
		"image_url": "http://apple.co.id/ip17/promag",
	}

	// melakukan konversi (encode)
	byte, err := json.Marshal(product)

	// mengecek error
	if err != nil {
		panic(err)
	}
	
	// menampilkan hasil
	// kalau punya map, maka jika dikonversi ke json. akan secara otomatis menjadi json dengan key dan valuenya
	fmt.Println(string(byte))
}

// membuat kode uji untuk json tag (decode)
func TestMapDecode(t *testing.T) {
	// membuat json string
	jsonString := `{"id":"P001","name":"Iphone 17 Promag","Price":"30000000","image_url":"http://apple.co.id/ip17/promag"}`

	// konversi ke bentuk bytes[]
	jsonBytes := []byte(jsonString)

	// membuat map sebagai wadah untuk menyimpan hasil decode
	var result map[string]interface{}

	// melakukan konversi (decode)
	err := json.Unmarshal(jsonBytes, &result)

	// mengecek error
	if err != nil {
		panic(err)
	}
	
	// menampilkan hasil
	fmt.Println(result)
	fmt.Println(result["id"])
	fmt.Println(result["name"])
	fmt.Println(result["image_url"])
}