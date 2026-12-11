package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/alexflint/go-arg"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/internal/generators"
)

type (
	arguments struct {
		Input  string `arg:"required" help:"path to source JSON"`
		Output string `arg:"required" help:"path to generated Go file"`
	}

	creatureData struct {
		Number           int                `json:"num"`
		Name             string             `json:"name"`
		Types            []string           `json:"types"`
		Abilities        map[string]string  `json:"abilities"`
		BaseStats        baseStats          `json:"baseStats"`
		GenderRatio      map[string]float64 `json:"genderRatio"`
		HeightM          float64            `json:"heightm"`
		WeightKG         float64            `json:"weightkg"`
		Color            string             `json:"color"`
		EggGroups        []string           `json:"eggGroups"`
		BaseSpecies      string             `json:"baseSpecies"`
		Forme            string             `json:"forme"`
		BaseForme        string             `json:"baseForme"`
		OtherFormes      []string           `json:"otherFormes"`
		FormeOrder       []string           `json:"formeOrder"`
		CosmeticFormes   []string           `json:"cosmeticFormes"`
		Prevo            string             `json:"prevo"`
		Evos             []string           `json:"evos"`
		EvoLevel         int                `json:"evoLevel"`
		EvoType          string             `json:"evoType"`
		EvoItem          string             `json:"evoItem"`
		EvoMove          string             `json:"evoMove"`
		EvoCondition     string             `json:"evoCondition"`
		EvoRegion        string             `json:"evoRegion"`
		Gender           string             `json:"gender"`
		Generation       int                `json:"gen"`
		Tier             string             `json:"tier"`
		RequiredItem     string             `json:"requiredItem"`
		RequiredItems    []string           `json:"requiredItems"`
		RequiredAbility  string             `json:"requiredAbility"`
		RequiredMove     string             `json:"requiredMove"`
		ChangesFrom      string             `json:"changesFrom"`
		BattleOnly       json.RawMessage    `json:"battleOnly"`
		IsNonstandard    json.RawMessage    `json:"isNonstandard"`
		CanGigantamax    json.RawMessage    `json:"canGigantamax"`
		PlaceholderFor   string             `json:"placeholderFor"`
		Tags             []string           `json:"tags"`
		Mother           string             `json:"mother"`
		CanHatch         bool               `json:"canHatch"`
		MaxHP            int                `json:"maxHP"`
		IsCosmeticForme  bool               `json:"isCosmeticForme"`
		CannotDynamax    bool               `json:"cannotDynamax"`
		RequiredTeraType string             `json:"requiredTeraType"`
	}

	baseStats struct {
		HP             int `json:"hp"`
		Attack         int `json:"atk"`
		Defense        int `json:"def"`
		SpecialAttack  int `json:"spa"`
		SpecialDefense int `json:"spd"`
		Speed          int `json:"spe"`
	}

	generatedCreature struct {
		ID           string
		Data         creatureData
		ShowdownData json.RawMessage
	}
)

// Generates the Go lookup tables and creature records from the full Showdown Pokédex.
func main() {
	var (
		args       arguments
		sourceData map[string]json.RawMessage
		creatures  []generatedCreature
		data       []byte
		output     bytes.Buffer
		err        error
	)

	arg.MustParse(&args)

	if data, err = os.ReadFile(args.Input); err != nil {
		fail(err)
	}

	if err = json.Unmarshal(data, &sourceData); err != nil {
		fail(err)
	}

	if creatures, err = decodeCreatures(sourceData); err != nil {
		fail(err)
	}

	if err = validate(creatures); err != nil {
		fail(err)
	}

	writeGeneratedHeader(&output)
	writeByNumber(&output, creatures)
	writeByName(&output, creatures)
	writeByID(&output, creatures)
	writeReferenceInit(&output, creatures)
	writeCatalog(&output, creatures)

	if err = generators.FormatAndWrite(args.Output, output.Bytes()); err != nil {
		fail(err)
	}
}

// Decodes Showdown's keyed Pokédex records into deterministic creature order.
func decodeCreatures(source map[string]json.RawMessage) (creatures []generatedCreature, err error) {
	var ids []string
	for id := range source {
		ids = append(ids, id)
	}

	sort.Strings(ids)
	creatures = make([]generatedCreature, 0, len(ids))
	for _, id := range ids {
		var item creatureData

		if err = json.Unmarshal(source[id], &item); err != nil {
			err = fmt.Errorf("decode creature %q: %w", id, err)
			return
		}

		creatures = append(creatures, generatedCreature{ID: id, Data: item, ShowdownData: bytes.TrimSpace(source[id])})
	}

	sort.Slice(creatures, func(left int, right int) (less bool) {
		if creatures[left].Data.Number == creatures[right].Data.Number {
			less = creatures[left].ID < creatures[right].ID
			return
		}

		less = creatures[left].Data.Number < creatures[right].Data.Number
		return
	})

	return
}

// Checks source identities, type names, and generated Go lookup names.
func validate(creatures []generatedCreature) (err error) {
	var (
		ids           map[string]bool = make(map[string]bool, len(creatures))
		idIdentifiers map[string]bool = make(map[string]bool, len(creatures))
		names         map[string]bool = make(map[string]bool, len(creatures))
		identifiers   map[string]bool = make(map[string]bool, len(creatures))
		baseNumbers   map[int]bool    = make(map[int]bool, len(creatures))
	)

	for _, item := range creatures {
		if item.ID == "" || item.Data.Name == "" || (!item.Data.IsCosmeticForme && len(item.Data.Types) == 0) {
			err = fmt.Errorf("invalid creature entry with ID %q", item.ID)
			return
		}

		idIdentifier := fieldName(item.ID)
		if ids[item.ID] || idIdentifiers[idIdentifier] {
			err = fmt.Errorf("duplicate creature ID or generated field %q", item.ID)
			return
		}

		var nameIdentifier string = fieldName(item.Data.Name)
		if !generators.IsExportedIdentifier(nameIdentifier) {
			err = fmt.Errorf("creature name %q cannot be used as a Go field", item.Data.Name)
			return
		}

		if names[item.Data.Name] || identifiers[nameIdentifier] {
			err = fmt.Errorf("duplicate creature name or generated field %q", item.Data.Name)
			return
		}

		for _, itemType := range item.Data.Types {
			if !types.Type(itemType).IsValid() {
				err = fmt.Errorf("creature %q has invalid type %q", item.Data.Name, itemType)
				return
			}
		}

		if isBaseForm(item.Data) && item.Data.Number > 0 {
			if baseNumbers[item.Data.Number] {
				err = fmt.Errorf("duplicate base creature number %d", item.Data.Number)
				return
			}

			baseNumbers[item.Data.Number] = true
		}

		ids[item.ID], idIdentifiers[idIdentifier], names[item.Data.Name], identifiers[nameIdentifier] = true, true, true, true
	}

	return
}

// Writes the generated file header and imports.
func writeGeneratedHeader(output *bytes.Buffer) {
	output.WriteString("// Code generated by go generate; DO NOT EDIT.\n\npackage creatures\n\nimport (\n\t\"encoding/json\"\n\t\"github.com/z46-dev/zpokemon/dex/abilities\"\n\t\"github.com/z46-dev/zpokemon/dex/items\"\n\t\"github.com/z46-dev/zpokemon/dex/moves\"\n\t\"github.com/z46-dev/zpokemon/dex/types\"\n)\n\n")
}

// Writes National Pokédex lookups for the base form of each numbered species.
func writeByNumber(output *bytes.Buffer, creatures []generatedCreature) {
	output.WriteString("var ByNumber = struct {\n")
	for _, item := range creatures {
		if isBaseForm(item.Data) && item.Data.Number > 0 {
			fmt.Fprintf(output, "\tN%04d *Creature\n", item.Data.Number)
		}
	}

	output.WriteString("}{\n")
	for _, item := range creatures {
		if isBaseForm(item.Data) && item.Data.Number > 0 {
			fmt.Fprintf(output, "\tN%04d: ByID.%s,\n", item.Data.Number, fieldName(item.ID))
		}
	}

	output.WriteString("}\n\n")
}

// Writes display-name lookups for all species and forms.
func writeByName(output *bytes.Buffer, creatures []generatedCreature) {
	output.WriteString("var ByName = struct {\n")
	for _, item := range creatures {
		fmt.Fprintf(output, "\t%s *Creature\n", fieldName(item.Data.Name))
	}

	output.WriteString("}{\n")
	for _, item := range creatures {
		fmt.Fprintf(output, "\t%s: ByID.%s,\n", fieldName(item.Data.Name), fieldName(item.ID))
	}

	output.WriteString("}\n\n")
}

// Writes stable Showdown-ID lookups and full data records.
func writeByID(output *bytes.Buffer, creatures []generatedCreature) {
	output.WriteString("var ByID = struct {\n")
	for _, item := range creatures {
		fmt.Fprintf(output, "\t%s *Creature\n", fieldName(item.ID))
	}

	output.WriteString("}{\n")
	for _, item := range creatures {
		fmt.Fprintf(output, "\t%s: &Creature{", fieldName(item.ID))
		writeCreatureLiteral(output, item)
		output.WriteString("},\n")
	}

	output.WriteString("}\n\n")
}

// Writes the package catalog using the same pointers as the named lookup tables.
func writeCatalog(output *bytes.Buffer, creatures []generatedCreature) {
	output.WriteString("var Pokedex = newCatalog(\n")
	for _, item := range creatures {
		fmt.Fprintf(output, "\tByID.%s,\n", fieldName(item.ID))
	}

	output.WriteString(")\n")
}

// Writes typed creature fields and the complete original Showdown record.
func writeCreatureLiteral(output *bytes.Buffer, item generatedCreature) {
	var typeNames []string
	for _, itemType := range item.Data.Types {
		typeNames = append(typeNames, "types."+generators.ExportedIdentifier(itemType))
	}

	fmt.Fprintf(output, "ID: %q, Number: %d, Name: %q, Types: []types.Type{%s}, Abilities: %s, GenderRatio: GenderRatio{Female: %s, Male: %s}, BaseStats: BaseStats{HP: %d, Attack: %d, Defense: %d, SpecialAttack: %d, SpecialDefense: %d, Speed: %d}, ",
		item.ID,
		item.Data.Number,
		item.Data.Name,
		join(typeNames, ","),
		abilityExpression(item.Data.Abilities),
		literal(item.Data.GenderRatio["female"]),
		literal(item.Data.GenderRatio["male"]),
		item.Data.BaseStats.HP,
		item.Data.BaseStats.Attack,
		item.Data.BaseStats.Defense,
		item.Data.BaseStats.SpecialAttack,
		item.Data.BaseStats.SpecialDefense,
		item.Data.BaseStats.Speed,
	)

	writeOptionalFields(output, item.Data)
	fmt.Fprintf(output, "ShowdownData: %s", literal(item.ShowdownData))
}

// Writes typed cross-record references after all generated pointers exist.
func writeReferenceInit(output *bytes.Buffer, creatures []generatedCreature) {
	output.WriteString("func init() {\n")
	for _, item := range creatures {
		var target string = "ByID." + fieldName(item.ID)
		writeCreatureReference(output, target, "BaseSpecies", item.Data.BaseSpecies, creatures)
		writeCreatureSlice(output, target, "OtherFormes", item.Data.OtherFormes, creatures)
		writeCreatureSlice(output, target, "FormeOrder", item.Data.FormeOrder, creatures)
		writeCreatureSlice(output, target, "CosmeticFormes", item.Data.CosmeticFormes, creatures)
		writeCreatureReference(output, target, "Prevo", item.Data.Prevo, creatures)
		writeCreatureSlice(output, target, "Evos", item.Data.Evos, creatures)
		writeCreatureReference(output, target, "ChangesFrom", item.Data.ChangesFrom, creatures)
		writeAbilityReference(output, target, "RequiredAbility", item.Data.RequiredAbility)
		writeMoveReference(output, target, "RequiredMove", item.Data.RequiredMove)
		writeMoveReference(output, target, "EvoMove", item.Data.EvoMove)
		writeItemReference(output, target, "RequiredItem", item.Data.RequiredItem)
		writeItemReference(output, target, "EvoItem", item.Data.EvoItem)
		writeItemSlice(output, target, "RequiredItems", item.Data.RequiredItems)
	}

	output.WriteString("}\n\n")
}

// Writes one pointer reference to another generated creature record.
func writeCreatureReference(output *bytes.Buffer, target string, field string, reference string, creatures []generatedCreature) {
	if reference != "" {
		if name, found := resolveCreatureName(reference, creatures); found {
			fmt.Fprintf(output, "\t%s.%s = ByName.%s\n", target, field, name)
		}
	}
}

// Writes a slice of pointers to generated creature records.
func writeCreatureSlice(output *bytes.Buffer, target string, field string, references []string, creatures []generatedCreature) {
	if len(references) == 0 {
		return
	}

	output.WriteString("\t")
	output.WriteString(target)
	output.WriteString(".")
	output.WriteString(field)
	output.WriteString(" = []*Creature{")
	for _, reference := range references {
		if name, found := resolveCreatureName(reference, creatures); found {
			output.WriteString("ByName.")
			output.WriteString(name)
			output.WriteString(",")
		}
	}

	output.WriteString("}\n")
}

// Resolves source names and IDs to generated creature record field names.
func resolveCreatureName(reference string, creatures []generatedCreature) (name string, found bool) {
	var normalized string = normalizeReference(reference)
	for _, item := range creatures {
		if normalizeReference(item.ID) == normalized || normalizeReference(item.Data.Name) == normalized {
			name = fieldName(item.Data.Name)
			found = true
			return
		}
	}

	return
}

// Writes an ability pointer from its display name.
func writeAbilityReference(output *bytes.Buffer, target string, field string, reference string) {
	if reference != "" {
		fmt.Fprintf(output, "\t%s.%s = abilities.ByName.%s\n", target, field, fieldName(reference))
	}
}

// Writes a move pointer from its display name.
func writeMoveReference(output *bytes.Buffer, target string, field string, reference string) {
	if reference != "" {
		fmt.Fprintf(output, "\t%s.%s = moves.ByName.%s\n", target, field, fieldName(reference))
	}
}

// Writes a pointer to an item in the generated item index.
func writeItemReference(output *bytes.Buffer, target string, field string, reference string) {
	if reference != "" {
		fmt.Fprintf(output, "\t%s.%s = items.ByName.%s\n", target, field, fieldName(reference))
	}
}

// Writes a slice of item pointers to the generated item index.
func writeItemSlice(output *bytes.Buffer, target string, field string, references []string) {
	if len(references) == 0 {
		return
	}

	output.WriteString("\t")
	output.WriteString(target)
	output.WriteString(".")
	output.WriteString(field)
	output.WriteString(" = []*items.Item{")
	for _, reference := range references {
		output.WriteString("items.ByName.")
		output.WriteString(fieldName(reference))
		output.WriteString(",")
	}

	output.WriteString("}\n")
}

// Writes the primary, secondary, hidden, and special ability pointers.
func abilityExpression(abilitiesBySlot map[string]string) (expression string) {
	var values []string
	for slot, id := range abilitiesBySlot {
		if id == "" {
			continue
		}

		var field string
		switch slot {
		case "0":
			field = "Primary"
		case "1":
			field = "Secondary"
		case "H":
			field = "Hidden"
		case "S":
			field = "Special"
		}

		values = append(values, field+": abilities.ByName."+fieldName(id))
	}

	sort.Strings(values)
	expression = "AbilitySlots{" + strings.Join(values, ",") + "}"
	return
}

// Normalizes reference names for resolving source record relationships.
func normalizeReference(reference string) (normalized string) {
	for _, character := range strings.ToLower(reference) {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') {
			normalized += string(character)
		}
	}

	return
}

// Writes optional, commonly used Showdown fields without dropping other source data.
func writeOptionalFields(output *bytes.Buffer, item creatureData) {
	fields := []struct {
		name  string
		value any
	}{
		{"HeightM", item.HeightM}, {"WeightKG", item.WeightKG}, {"Color", item.Color},
		{"EggGroups", item.EggGroups}, {"Forme", item.Forme}, {"BaseForme", item.BaseForme},
		{"EvoLevel", item.EvoLevel}, {"EvoType", item.EvoType},
		{"EvoCondition", item.EvoCondition}, {"EvoRegion", item.EvoRegion},
		{"Gender", item.Gender}, {"Gen", item.Generation}, {"Tier", item.Tier},
		{"BattleOnly", item.BattleOnly}, {"IsNonstandard", item.IsNonstandard},
		{"CanGigantamax", item.CanGigantamax}, {"PlaceholderFor", item.PlaceholderFor}, {"Tags", item.Tags},
		{"Mother", item.Mother}, {"CanHatch", item.CanHatch}, {"MaxHP", item.MaxHP},
		{"IsCosmeticForme", item.IsCosmeticForme}, {"CannotDynamax", item.CannotDynamax}, {"RequiredTeraType", item.RequiredTeraType},
	}

	for _, field := range fields {
		fmt.Fprintf(output, "%s: %s, ", field.name, literal(field.value))
	}
}

// Converts source values to deterministic Go composite literals.
func literal(value any) (result string) {
	var err error
	if result, err = generators.GoLiteral(value); err != nil {
		panic(err)
	}

	return
}

// Identifies a base form from Showdown's form fields.
func isBaseForm(item creatureData) (baseForm bool) {
	baseForm = item.Forme == "" || item.Name == item.BaseSpecies
	return
}

// Converts a data name into a valid exported Go field name.
func fieldName(name string) (identifier string) {
	identifier = generators.ExportedIdentifier(name)
	if !generators.IsExportedIdentifier(identifier) {
		identifier = "ID" + identifier
	}

	return
}

// Joins generated type expressions without importing an additional formatter.
func join(values []string, separator string) (result string) {
	for index, value := range values {
		if index > 0 {
			result += separator
		}

		result += value
	}

	return
}

// Prints a generation error and exits unsuccessfully.
func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
