package belajar_go_lang_json

import (
	"encoding/json"
	"fmt"
	"testing"
)

// json array
// selain tipe dalam bentuk object, biasanya dalam JSON, kita kadang menggunakan tipe data Array
// array di json mirip dengan array di javascript, dia berisikan tipe data primitive, atau tipe data kompleks (object/array)
// di golang, JSON array direpresentasikan dalam bentuk slice
// konversi dari JSON atau ke JSON dilakukan secara otomatis oleh package json menggunakan tipe data slice

// membuat struct baru
type CustomerArray struct {
	FirstName, MiddleName, Lastname string
	Age int32
	Married bool
	Hobbies []string
}

// membuat kode uji untuk encode data objet dengan array ke JSON
func TestJSONArrayEncode(t *testing.T) {
	// membuat data customer baru
	customer := CustomerArray{
		FirstName: "Taufik",
		MiddleName: "Hidayat",
		Lastname: "S.Tr.Kom",
		Age: 20,
		Married: true,
		Hobbies: []string{"Ngoding", "Gaming", "Reading", "Watching", "Bycecling"},
	}

	// melakukan konversi ke json (encode) dari object
	bytes, _ := json.Marshal(customer)

	// menampilkan hasil ke terminal
	fmt.Println(string(bytes))
}

// membuat kode uji untuk decode data JSON ke bentuk data primitive
func TestJSONArrayDecode(t *testing.T) {
	// membuat json string
	jsonString := `{"FirstName":"Taufik","MiddleName":"Hidayat","Lastname":"S.Tr.Kom","Age":20,"Married":true,"Hobbies":["Ngoding","Gaming","Reading","Watching","Bycecling"]}`

	// melakukan konversi string ke bytes[]
	jsonBytes := []byte(jsonString)

	// membuat data customer array kosong
	customerArray := &CustomerArray{}

	// melakukan decode
	err := json.Unmarshal(jsonBytes, customerArray)

	// melakukan pengecekan error
	if err != nil {
		panic(err)
	}

	// menampilkan ke terminal
	fmt.Println(customerArray)
}

// membuat struct baru
type Address struct{
	Street, Country, PostalCode string
}

// membuat struct baru untuk Customer dengan penambahan Address (complex)
type CustomerComplex struct {
	FirstName, MiddleName, Lastname string
	Age int32
	Married bool
	Hobbies []string
	Addresses []Address
}

// membuat kode uji untuk konversi (encode) data ke bentuk json complex
func TestJSONComplexEncode(t *testing.T) {
	// membuat data customer baru
	customer := CustomerComplex{
		FirstName: "Taufik",
		// MiddleName: "Hidayat",
		// Lastname: "S.Tr.Kom",
		// Age: 20,
		// Married: true,
		Hobbies: []string{"Ngoding", "Gaming", "Reading", "Watching", "Bycecling"},
		// untuk penulisan data yang complex di struct disesuaikan 
		Addresses: []Address{
			{
				Street: "Jalan Belum Ada 1",
				Country: "Indonesia",
				PostalCode: "123xxx",
			},
			{
				Street: "Jalan Belum Ada 2",
				Country: "Japan",
				PostalCode: "123yyy",
			},
			{
				Street: "Jalan Belum Ada 3",
				Country: "Malaysia",
				PostalCode: "123zzz",
			},
		},
	}

	// melakukan konversi ke json (encode) dari object
	bytes, _ := json.Marshal(customer)

	// menampilkan hasil ke terminal
	fmt.Println(string(bytes))
}

// membuat kode uji untuk decode data JSON complex ke bentuk data primitive
func TestJSONComplexDecode(t *testing.T) {
	// membuat json array/json string
	jsonString := `{"FirstName":"Taufik","MiddleName":"","Lastname":"","Age":0,"Married":false,"Hobbies":["Ngoding","Gaming","Reading","Watching","Bycecling"],"Addresses":[{"Street":"Jalan Belum Ada 1","Country":"Indonesia","PostalCode":"123xxx"},{"Street":"Jalan Belum Ada 2","Country":"Japan","PostalCode":"123yyy"},{"Street":"Jalan Belum Ada 3","Country":"Malaysia","PostalCode":"123zzz"}]}`

	// melakukan konversi string ke bytes[]
	jsonBytes := []byte(jsonString)

	// membuat data customer array kosong
	CustomerComplex := &CustomerComplex{}

	// melakukan decode
	err := json.Unmarshal(jsonBytes, CustomerComplex)

	// melakukan pengecekan error
	if err != nil {
		panic(err)
	}

	// menampilkan ke terminal
	fmt.Println(CustomerComplex)
	fmt.Println(CustomerComplex.Hobbies)
	fmt.Println(CustomerComplex.Addresses)
}

// decode JSON array
// selain menggunakan array pada attribute di object
// kita juga bisa melakukan encode atau decode langsung JSON array nya
// encode dan decode JSON array bisa menggunakan tipe data slice

// membuat kode uji untuk konversi (encode) data (hanya array Address) ke bentuk json complex
func TestOnlyArrayJSONEncode(t *testing.T) {
	// membuat data array baru
	addresses := []Address{
		{
			Street: "Jalan Belum Ada 1",
			Country: "Indonesia",
			PostalCode: "123xxx",
		},
		{
			Street: "Jalan Belum Ada 2",
			Country: "Japan",
			PostalCode: "123yyy",
		},
		{
			Street: "Jalan Belum Ada 3",
			Country: "Malaysia",
			PostalCode: "123zzz",
		},
	}

	// melakukan konversi ke json (encode) dari object
	bytes, _ := json.Marshal(addresses)

	// menampilkan hasil ke terminal
	fmt.Println(string(bytes))
}

// membuat kode uji untuk decode data JSON Array (hanya array milik json nya saja)
func TestOnlyArrayJSONDecode(t *testing.T) {
	// membuat json array/json string
	jsonString := `[{"Street":"Jalan Belum Ada 1","Country":"Indonesia","PostalCode":"123xxx"},{"Street":"Jalan Belum Ada 2","Country":"Japan","PostalCode":"123yyy"},{"Street":"Jalan Belum Ada 3","Country":"Malaysia","PostalCode":"123zzz"}]`

	// melakukan konversi string ke bytes[]
	jsonBytes := []byte(jsonString)

	// karena datanya adalah array / slice, maka tipe data nya yang digunakan sebagai tempat-
	// penyimpanan hasil decode juga di sesuaikan
	addresses := &[]Address{}

	// melakukan decode
	err := json.Unmarshal(jsonBytes, addresses)

	// melakukan pengecekan error
	if err != nil {
		panic(err)
	}

	// menampilkan ke terminal
	fmt.Println(addresses)
}