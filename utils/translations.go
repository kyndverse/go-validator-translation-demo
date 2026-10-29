package utils

import (
	"errors"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	id_translations "github.com/go-playground/validator/v10/translations/id"
)

// InitIndonesianTranslator initializes and returns an Indonesian translator
// Can be reused across the application for consistent translations
func InitIndonesianTranslator() (ut.Translator, error) {
	idLocale := id.New()
	uni := ut.New(idLocale, idLocale)
	trans, found := uni.GetTranslator("id")
	if !found {
		return nil, errors.New("Indonesian translator not found")
	}

	// Register default translations
	if err := id_translations.RegisterDefaultTranslations(nil, trans); err != nil {
		return nil, err
	}

	return trans, nil
}