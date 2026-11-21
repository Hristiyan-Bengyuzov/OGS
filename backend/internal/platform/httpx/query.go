package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"

	"ogs/internal/platform/apperr"
	"ogs/internal/platform/validation"
)

func DecodeQuery(r *http.Request, dst any) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("decode query: %T is not a pointer to a struct", dst)
	}

	fields, err := setQueryFields(r.URL.Query(), v.Elem())
	if err != nil {
		return err
	}
	trimStrings(v)

	err = validation.Struct(dst)
	var appErr *apperr.Error
	if err != nil && !errors.As(err, &appErr) {
		return err
	}
	if appErr != nil {
		for name, msg := range appErr.Fields {
			if _, ok := fields[name]; !ok {
				fields[name] = msg
			}
		}
	}
	if len(fields) > 0 {
		return apperr.Validation(fields)
	}
	return nil
}

func setQueryFields(q url.Values, v reflect.Value) (map[string]string, error) {
	fields := map[string]string{}
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		name := f.Tag.Get("query")
		if name == "" || name == "-" || !f.IsExported() {
			continue
		}
		raw := q.Get(name)
		if raw == "" {
			continue
		}
		msg, err := setQueryValue(v.Field(i), raw)
		if err != nil {
			return nil, fmt.Errorf("decode query field %s: %w", f.Name, err)
		}
		if msg != "" {
			fields[name] = msg
		}
	}
	return fields, nil
}

func setQueryValue(field reflect.Value, raw string) (string, error) {
	if field.Kind() == reflect.Pointer {
		elem := reflect.New(field.Type().Elem())
		msg, err := setQueryValue(elem.Elem(), raw)
		if err == nil && msg == "" {
			field.Set(elem)
		}
		return msg, err
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, field.Type().Bits())
		if err != nil {
			return "must be a whole number", nil
		}
		field.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, field.Type().Bits())
		if err != nil {
			return "must be a whole number of 0 or more", nil
		}
		field.SetUint(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return "must be true or false", nil
		}
		field.SetBool(b)
	default:
		return "", fmt.Errorf("unsupported type %s", field.Type())
	}
	return "", nil
}
