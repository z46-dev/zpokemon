package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/alexflint/go-arg"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/internal/generators"
)

type (
	arguments struct {
		Input  string `arg:"required" help:"path to source JSON"`
		Output string `arg:"required" help:"path to generated Go file"`
	}

	moveData struct {
		Number        int             `json:"num"`
		Accuracy      json.RawMessage `json:"accuracy"`
		BasePower     int             `json:"basePower"`
		Category      string          `json:"category"`
		IsNonstandard string          `json:"isNonstandard"`
		Name          string          `json:"name"`
		PP            int             `json:"pp"`
		Priority      int             `json:"priority"`
		Target        string          `json:"target"`
		Type          string          `json:"type"`
		Flags         map[string]int  `json:"flags"`
	}

	generatedMove struct {
		ID           string
		Data         moveData
		Accuracy     int
		AlwaysHits   bool
		ShowdownData json.RawMessage
	}
)

// Generates move records and constants from the full Showdown move table.
func main() {
	var (
		args   arguments
		source map[string]json.RawMessage
		moves  []generatedMove
		data   []byte
		output bytes.Buffer
		err    error
	)

	arg.MustParse(&args)

	if data, err = os.ReadFile(args.Input); err != nil {
		fail(err)
	}

	if err = json.Unmarshal(data, &source); err != nil {
		fail(err)
	}

	if moves, err = decodeMoves(source); err != nil {
		fail(err)
	}

	if err = validate(moves); err != nil {
		fail(err)
	}

	writeGeneratedHeader(&output, moves)
	writeByName(&output, moves)
	writeByID(&output, moves)
	writeCatalog(&output, moves)

	if err = generators.FormatAndWrite(args.Output, output.Bytes()); err != nil {
		fail(err)
	}
}

// Decodes keyed move data and converts accuracy's true value into an explicit field.
func decodeMoves(source map[string]json.RawMessage) (moves []generatedMove, err error) {
	var ids []string
	for id := range source {
		ids = append(ids, id)
	}

	sort.Strings(ids)
	moves = make([]generatedMove, 0, len(ids))

	for _, id := range ids {
		var (
			item      moveData
			accuracy  any
			generated generatedMove
		)

		if err = json.Unmarshal(source[id], &item); err != nil {
			err = fmt.Errorf("decode move %q: %w", id, err)
			return
		}

		if err = json.Unmarshal(item.Accuracy, &accuracy); err != nil {
			err = fmt.Errorf("decode accuracy for move %q: %w", id, err)
			return
		}

		generated.ID, generated.Data, generated.ShowdownData = id, item, bytes.TrimSpace(source[id])
		switch value := accuracy.(type) {
		case bool:
			generated.AlwaysHits = value
		case float64:
			generated.Accuracy = int(value)
		default:
			err = fmt.Errorf("move %q has unsupported accuracy %T", id, accuracy)
			return
		}

		moves = append(moves, generated)
	}

	return
}

// Validates source IDs, names, types, categories, and target constants.
func validate(moves []generatedMove) (err error) {
	var (
		ids             map[string]bool = make(map[string]bool, len(moves))
		idIdentifiers   map[string]bool = make(map[string]bool, len(moves))
		names           map[string]bool = make(map[string]bool, len(moves))
		nameIdentifiers map[string]bool = make(map[string]bool, len(moves))
		categories      map[string]bool = make(map[string]bool)
		targets         map[string]bool = make(map[string]bool)
	)

	for _, item := range moves {
		if item.ID == "" || item.Data.Name == "" || item.Data.Category == "" || item.Data.Target == "" {
			err = fmt.Errorf("invalid move entry with ID %q", item.ID)
			return
		}

		if !types.Type(item.Data.Type).IsValid() {
			err = fmt.Errorf("move %q has invalid type %q", item.Data.Name, item.Data.Type)
			return
		}

		var idIdentifier, nameIdentifier string = fieldName(item.ID), fieldName(item.Data.Name)

		if ids[item.ID] || idIdentifiers[idIdentifier] {
			err = fmt.Errorf("duplicate move ID or generated field %q", item.ID)
			return
		}

		if names[item.Data.Name] || nameIdentifiers[nameIdentifier] {
			err = fmt.Errorf("duplicate move name or generated field %q", item.Data.Name)
			return
		}

		ids[item.ID], idIdentifiers[idIdentifier] = true, true
		names[item.Data.Name], nameIdentifiers[nameIdentifier] = true, true
		categories[item.Data.Category] = true
		targets[item.Data.Target] = true
	}

	for category := range categories {
		if !generators.IsExportedIdentifier("Category" + generators.ExportedIdentifier(category)) {
			err = fmt.Errorf("move category %q cannot be used as a Go constant", category)
			return
		}
	}

	for target := range targets {
		if !generators.IsExportedIdentifier("Target" + generators.ExportedIdentifier(target)) {
			err = fmt.Errorf("move target %q cannot be used as a Go constant", target)
			return
		}
	}

	return
}

// Writes generated category and target constants.
func writeGeneratedHeader(output *bytes.Buffer, moves []generatedMove) {
	var (
		categories map[string]bool = make(map[string]bool)
		targets    map[string]bool = make(map[string]bool)
	)

	for _, item := range moves {
		categories[item.Data.Category] = true
		targets[item.Data.Target] = true
	}

	var categoryNames []string
	for category := range categories {
		categoryNames = append(categoryNames, category)
	}

	sort.Strings(categoryNames)
	var targetNames []string
	for target := range targets {
		targetNames = append(targetNames, target)
	}

	sort.Strings(targetNames)
	output.WriteString("// Code generated by go generate; DO NOT EDIT.\n\npackage moves\n\nimport (\n\t\"encoding/json\"\n\t\"github.com/z46-dev/zpokemon/dex/types\"\n)\n\nconst (\n")
	for _, category := range categoryNames {
		fmt.Fprintf(output, "\tCategory%s Category = %q\n", generators.ExportedIdentifier(category), category)
	}

	output.WriteString(")\n\nconst (\n")
	for _, target := range targetNames {
		fmt.Fprintf(output, "\tTarget%s Target = %q\n", generators.ExportedIdentifier(target), target)
	}

	output.WriteString(")\n\nconst (\n")
	var flags map[string]bool = make(map[string]bool)
	for _, item := range moves {
		for name := range item.Data.Flags {
			flags[name] = true
		}
	}
	var flagNames []string
	for name := range flags {
		flagNames = append(flagNames, name)
	}
	sort.Strings(flagNames)
	for index, name := range flagNames {
		fmt.Fprintf(output, "\tFlag%s Flags = 1 << %d\n", flagField(name), index)
	}
	output.WriteString(")\n\n")
}

// Writes display-name lookup fields for all moves.
func writeByName(output *bytes.Buffer, moves []generatedMove) {
	output.WriteString("var ByName = struct {\n")
	for _, item := range moves {
		fmt.Fprintf(output, "\t%s *Move\n", fieldName(item.Data.Name))
	}

	output.WriteString("}{\n")
	for _, item := range moves {
		fmt.Fprintf(output, "\t%s: ByID.%s,\n", fieldName(item.Data.Name), fieldName(item.ID))
	}

	output.WriteString("}\n\n")
}

// Writes stable Showdown-ID lookup fields and all source data.
func writeByID(output *bytes.Buffer, moves []generatedMove) {
	output.WriteString("var ByID = struct {\n")
	for _, item := range moves {
		fmt.Fprintf(output, "\t%s *Move\n", fieldName(item.ID))
	}

	output.WriteString("}{\n")
	for _, item := range moves {
		fmt.Fprintf(output, "\t%s: &Move{", fieldName(item.ID))
		writeMoveLiteral(output, item)
		output.WriteString("},\n")
	}

	output.WriteString("}\n\n")
}

// Writes the built-in move catalog using the same pointers as the named lookups.
func writeCatalog(output *bytes.Buffer, moves []generatedMove) {
	output.WriteString("var MoveDex = newCatalog(\n")
	for _, item := range moves {
		fmt.Fprintf(output, "\tByID.%s,\n", fieldName(item.ID))
	}

	output.WriteString(")\n")
}

// Writes typed move fields and the complete original Showdown record.
func writeMoveLiteral(output *bytes.Buffer, item generatedMove) {
	fmt.Fprintf(output, "ID: %q, Number: %d, Name: %q, Type: types.%s, Category: Category%s, BasePower: %d, Accuracy: %d, AlwaysHits: %t, PP: %d, Priority: %d, Target: Target%s, Flags: %s, IsNonstandard: %q, ShowdownData: %s",
		item.ID,
		item.Data.Number,
		item.Data.Name,
		generators.ExportedIdentifier(item.Data.Type),
		generators.ExportedIdentifier(item.Data.Category),
		item.Data.BasePower,
		item.Accuracy,
		item.AlwaysHits,
		item.Data.PP,
		item.Data.Priority,
		generators.ExportedIdentifier(item.Data.Target),
		flagExpression(item.Data.Flags),
		item.Data.IsNonstandard,
		literal(item.ShowdownData),
	)
}

// Combines generated flag constants into a typed bitset expression.
func flagExpression(flags map[string]int) (expression string) {
	var names []string
	for name := range flags {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		expression = "0"
		return
	}
	for index, name := range names {
		if index > 0 {
			expression += " | "
		}
		expression += "Flag" + flagField(name)
	}
	return
}

// Converts Showdown's compact flag keys into readable Go identifiers.
func flagField(name string) (field string) {
	switch name {
	case "allyanim":
		field = "AllyAnim"
	case "bypasssub":
		field = "BypassSub"
	case "cantusetwice":
		field = "CantUseTwice"
	case "failcopycat":
		field = "FailCopycat"
	case "failencore":
		field = "FailEncore"
	case "failinstruct":
		field = "FailInstruct"
	case "failmefirst":
		field = "FailMeFirst"
	case "failmimic":
		field = "FailMimic"
	case "futuremove":
		field = "FutureMove"
	case "mustpressure":
		field = "MustPressure"
	case "noassist":
		field = "NoAssist"
	case "noparentalbond":
		field = "NoParentalBond"
	case "nosketch":
		field = "NoSketch"
	case "nosleeptalk":
		field = "NoSleepTalk"
	case "pledgecombo":
		field = "PledgeCombo"
	default:
		field = generators.ExportedIdentifier(name)
	}
	return
}

// Converts source values to deterministic Go composite literals.
func literal(value any) (result string) {
	var err error
	if result, err = generators.GoLiteral(value); err != nil {
		panic(err)
	}

	return
}

// Converts a data name into a valid exported Go field name.
func fieldName(name string) (identifier string) {
	identifier = generators.ExportedIdentifier(name)
	if !generators.IsExportedIdentifier(identifier) {
		identifier = "Move" + identifier
	}

	return
}

// Prints a generation error and exits unsuccessfully.
func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
