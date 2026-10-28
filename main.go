package main

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	id_translations "github.com/go-playground/validator/v10/translations/id"
)

type User struct {
	Name  string `json:"name"  validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age"   validate:"gte=17,lte=60"`
}

func main() {
	// Buat locale + universal translator
	idLocale := id.New()
	uni := ut.New(idLocale, idLocale) // (fallback, supported...)
	trans, found := uni.GetTranslator("id")
	if !found {
		fmt.Println("Indonesian translator not found")
	}

	// Buat validator
	validate := validator.New()

	// Pakai json tag sebagai nama field (bukan nama field Go)
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	validate.RegisterTranslation("required", trans,
		func(ut ut.Translator) error {
			return ut.Add("required", "{0} tidak boleh kosong", true) // true = override
		},
		func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T("required", fe.Field())
			return t
		},
	)

	// Daftarkan terjemahan bawaan
	if err := id_translations.RegisterDefaultTranslations(validate, trans); err != nil {
		fmt.Println("error register translation")
	}

	// Contoh Validasi dan terjemahkan
	err := validate.Struct(User{Name: "Namaku benar", Email: "bukan-email", Age: 10})
	if err != nil {
		errors := formatErrors(err, trans)

		// Penggunaan di halaman
		if errors["name"] != "" {
			fmt.Println("Error nama dirender:", errors["name"])
		}

		if errors["email"] != "" {
			fmt.Println("Error email dirender:", errors["email"])
		}

		if errors["age"] != "" {
			fmt.Println("Error age dirender:", errors["age"])
		}
	}
}

func formatErrors(err error, trans ut.Translator) map[string]string {
	out := map[string]string{}
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range errs {
			out[fe.Field()] = fe.Translate(trans) // fe.Field() = nama dari json tag
		}
	}
	return out
}
