package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"testing"
)

// json tag
// secara default atribut yang terdapat di Struct dan JSON akan di mapping sesuai dengan nama atribut yang sama (case sensitive)
// namun kadang ada style yang berbeda antara penamaan attribute di struct dan di JSON, misal-
// di JSON kita ingin menggunakan snake_case (huruf kecil semua di pisah dengan simbol underscore),-
// tapi di struct kita menggunakan PascalCase (huruf besar diawal setiap kata)
// untungnya, package json mendukung tag reflection
// sehingga kita bisa menambahkan tag reflection dengan nama json, lalu diikuti dengan attribute yang-
// kita inginkan ketika konversi dari atau ke JSON

// membuat struct dengan implementasi json tag
type Product struct{
	Id string `json:"id"`
	Name string `json:"name"`
	Price string `json:"price"`
	ImageURL string `json:"image_url"`
}

// membuat kode uji untuk json tag (encode)
func TestJSONTagEncode(t *testing.T) {
	// membuat object baru
	product := Product{
		Id: "P001",
		Name: "Iphone 17 Promag",
		Price: "30000000",
		ImageURL: "http://apple.co.id/ip17/promag",
	}

	// melakukan konversi (endocde)
	bytes, _ := json.Marshal(product)
	
	// menampilkan hasil
	// dengan menggunakan tag json, maka attribute yang ada pada struct akan diubah secara otmatis menjadi snake_case
	fmt.Println(string(bytes))
}

// membuat kode uji untuk json tag (decode)
func TestJSONTagDecode(t *testing.T) {
	// membuat json string
	jsonString := `{"Id":"P001","Name":"Iphone 17 Promag","Price":"30000000","Image_URL":"http://apple.co.id/ip17/promag"}`

	// konversi ke bentuk bytes[]
	jsonBytes := []byte(jsonString)

	// membuat object product kosong (pointer)
	product := &Product{}

	// melakukan konversi (decode)
	err := json.Unmarshal(jsonBytes, product)

	// mengecek error
	if err != nil {
		panic(err)
	}
	
	// menampilkan hasil
	// maka hasilnya akan secara otomatis menyesuaikan struct, karena sudah diberikan json tag,-
	// namun untuk ImageURL yang seharusnya json tag nya adalah 'image_url', maka tidak masuk.-
	// karena formatnya harus ada underscore '_', agar satanya bisa masuk dan sesuai dengan ketentuan json tag
	fmt.Println(product)
}