package i18n

import (
	"reflect"
	"testing"
)

func TestEveryLanguageHasACatalog(t *testing.T) {
	for _, language := range languagesByCode {
		if _, found := catalogs[language]; !found {
			t.Errorf("%s has no catalog", language)
		}
	}
}

func TestEveryCatalogIsComplete(t *testing.T) {
	for language, messages := range catalogs {
		t.Run(string(language), func(t *testing.T) {
			requireEveryField(t, reflect.ValueOf(messages))
		})
	}
}

func requireEveryField(t *testing.T, group reflect.Value) {
	t.Helper()
	for field, value := range group.Fields() {
		if value.IsZero() {
			t.Errorf("%s.%s is missing", group.Type().Name(), field.Name)
			continue
		}
		if value.Kind() == reflect.Struct {
			requireEveryField(t, value)
		}
	}
}
