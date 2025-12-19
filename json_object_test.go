package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"testing"
)

// JSON object
// pada kode sebelumnya kita sudah belajar konversi/encode data primitive golang (string, number, boolean)-
// memang bisa dilakukan secara langsung, akan tetapi hal ini tidak sesuai dengan ketentuan kontrak JSON
// sehingga yang memenuhi kontrak adalah data yang bentuknya adalah Object dan Array (key, value)
// sehingga idealnya bentuknya seperti ini :
// {
// "firstName": "Taufik"
// "lastName": "Hidayat"
// }

// struct
// JSON object di golang direpresentasikan dengan tipe data struct
// dimana setiap attribute di JSON object merupakan attribute di struct
// jadi kalau mau mengkonversi data ke JSON dengan encode, maka harus membuat dan menyimpan ke dalam struct

// membuat struct
type Customer struct {
	FirstName, MiddleName, Lastname string
	Age int32
	Married bool
}

// membuat kode uji konversi (encode) data struct ke JSON
func TestEncodeToJSON(t *testing.T) {
	// membuat data customer
	customer := Customer{
		FirstName: "Muhammad",
		MiddleName: "Ilham",
		Lastname: "Nurizky",
		Age: 17,
		Married: false,
	}

	// melakukan konversi dari data struct ke JSON
	bytes, err := json.Marshal(customer)

	// mengecek error
	if err != nil {
		panic(err)
	}

	// menampilkan ke terminal, dengan konversi bytes ke string
	fmt.Println(string(bytes))
}