package validator

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	id_translations "github.com/go-playground/validator/v10/translations/id"
)

// Validator wraps the go-playground/validator with Indonesian translations
type Validator struct {
	validate   *validator.Validate
	translator ut.Translator
	locale     string
}

// NewValidator creates a new validator instance with Indonesian translations
func NewValidator() (*Validator, error) {
	idLocale := id.New()
	uni := ut.New(idLocale, idLocale) // (fallback, supported...)
	trans, found := uni.GetTranslator("id")
	if !found {
		return nil, errors.New("Indonesian translator not found")
	}

	validate := validator.New()

	// Pakai json tag sebagai nama field (bukan nama field Go)
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register validation errors translation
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
		return nil, err
	}

	return &Validator{
		validate:   validate,
		translator: trans,
		locale:     "id",
	}, nil
}

// ValidateStruct validates a struct and returns translated errors
func (v *Validator) ValidateStruct(user any) map[string]string {
	if err := v.validate.Struct(user); err != nil {
		return v.formatErrors(err)
	}
	return nil
}

func (v *Validator) formatErrors(err error) map[string]string {
	out := map[string]string{}
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range errs {
			out[fe.Field()] = fe.Translate(v.translator)
		}
	}
	return out
}

// GetLocale returns the current locale
func (v *Validator) GetLocale() string {
	return v.locale
}
