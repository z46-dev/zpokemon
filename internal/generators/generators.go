// Package generators provides shared helpers for repository data generators.
package generators

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ExportedIdentifier converts a data name into an exported Go identifier.
func ExportedIdentifier(name string) (identifier string) {
	for _, part := range strings.FieldsFunc(name, func(character rune) (satisfies bool) {
		satisfies = !((character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (character >= '0' && character <= '9'))
		return
	}) {
		identifier += strings.ToUpper(part[:1]) + part[1:]
	}

	return
}

// IsExportedIdentifier reports whether a string is a valid exported Go identifier.
func IsExportedIdentifier(identifier string) (valid bool) {
	valid = token.IsIdentifier(identifier) && ast.IsExported(identifier)
	return
}

// FormatAndWrite formats generated Go source and writes it to a file.
func FormatAndWrite(path string, source []byte) (err error) {
	var formatted []byte

	if formatted, err = format.Source(source); err != nil {
		err = fmt.Errorf("format generated Go source: %w", err)
		return
	}

	if err = os.WriteFile(path, formatted, 0600); err != nil {
		err = fmt.Errorf("write generated Go source: %w", err)
		return
	}

	return
}

// GoLiteral converts a JSON-compatible Go value into a deterministic Go expression.
func GoLiteral(value any) (literal string, err error) {
	var output bytes.Buffer
	if err = writeGoLiteral(&output, value); err != nil {
		return
	}

	literal = output.String()
	return
}

// Writes one JSON-compatible value as Go source.
func writeGoLiteral(output *bytes.Buffer, value any) (err error) {
	switch typedValue := value.(type) {
	case nil:
		output.WriteString("nil")
	case bool:
		output.WriteString(strconv.FormatBool(typedValue))
	case string:
		output.WriteString(strconv.Quote(typedValue))
	case json.RawMessage:
		output.WriteString("json.RawMessage(")
		output.WriteString(strconv.Quote(string(typedValue)))
		output.WriteByte(')')
	case float64:
		output.WriteString("float64(")
		output.WriteString(strconv.FormatFloat(typedValue, 'g', -1, 64))
		output.WriteString(")")
	case int:
		output.WriteString(strconv.Itoa(typedValue))
	case int64:
		output.WriteString(strconv.FormatInt(typedValue, 10))
	case uint:
		output.WriteString(strconv.FormatUint(uint64(typedValue), 10))
	case uint64:
		output.WriteString(strconv.FormatUint(typedValue, 10))
	case []any:
		output.WriteString("[]any{")
		for _, item := range typedValue {
			if err = writeGoLiteral(output, item); err != nil {
				return
			}
			output.WriteByte(',')
		}
		output.WriteByte('}')
	case []string:
		output.WriteString("[]string{")
		for _, item := range typedValue {
			output.WriteString(strconv.Quote(item))
			output.WriteString(",")
		}

		output.WriteByte('}')
	case map[string][]string:
		var keys []string
		for key := range typedValue {
			keys = append(keys, key)
		}

		sort.Strings(keys)
		output.WriteString("map[string][]string{")
		for _, key := range keys {
			output.WriteString(strconv.Quote(key))
			output.WriteString(":[]string{")
			for _, item := range typedValue[key] {
				output.WriteString(strconv.Quote(item))
				output.WriteString(",")
			}

			output.WriteByte('}')
			output.WriteByte(',')
		}

		output.WriteByte('}')
	case map[string]string:
		var keys []string
		for key := range typedValue {
			keys = append(keys, key)
		}

		sort.Strings(keys)
		output.WriteString("map[string]string{")
		for _, key := range keys {
			output.WriteString(strconv.Quote(key))
			output.WriteString(":")
			output.WriteString(strconv.Quote(typedValue[key]))
			output.WriteString(",")
		}

		output.WriteByte('}')
	case map[string]int:
		var keys []string
		for key := range typedValue {
			keys = append(keys, key)
		}

		sort.Strings(keys)
		output.WriteString("map[string]int{")
		for _, key := range keys {
			output.WriteString(strconv.Quote(key))
			output.WriteString(":")
			output.WriteString(strconv.Itoa(typedValue[key]))
			output.WriteString(",")
		}

		output.WriteByte('}')
	case map[string]float64:
		var keys []string
		for key := range typedValue {
			keys = append(keys, key)
		}

		sort.Strings(keys)
		output.WriteString("map[string]float64{")
		for _, key := range keys {
			output.WriteString(strconv.Quote(key))
			output.WriteString(":")
			output.WriteString(strconv.FormatFloat(typedValue[key], 'g', -1, 64))
			output.WriteString(",")
		}

		output.WriteByte('}')
	case map[string]any:
		var keys []string
		for key := range typedValue {
			keys = append(keys, key)
		}

		sort.Strings(keys)
		output.WriteString("map[string]any{")
		for _, key := range keys {
			output.WriteString(strconv.Quote(key))
			output.WriteString(":")
			if err = writeGoLiteral(output, typedValue[key]); err != nil {
				return
			}

			output.WriteByte(',')
		}

		output.WriteByte('}')
	default:
		err = fmt.Errorf("cannot generate Go literal for %T", value)
	}

	return
}
