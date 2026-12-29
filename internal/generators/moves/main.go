package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"

	"github.com/alexflint/go-arg"
	dexmoves "github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/internal/generators"
)

type (
	arguments struct {
		Input  string `arg:"required" help:"path to source JSON"`
		Output string `arg:"required" help:"path to generated Go file"`
	}

	moveData struct {
		Number            int             `json:"num"`
		Accuracy          json.RawMessage `json:"accuracy"`
		IgnoreEvasion     bool            `json:"ignoreEvasion"`
		IgnoreDefensive   bool            `json:"ignoreDefensive"`
		IgnoreImmunity    json.RawMessage `json:"ignoreImmunity"`
		BasePower         int             `json:"basePower"`
		BasePowerCallback bool            `json:"basePowerCallback"`
		Category          string          `json:"category"`
		IsNonstandard     string          `json:"isNonstandard"`
		Name              string          `json:"name"`
		PP                int             `json:"pp"`
		Priority          int             `json:"priority"`
		CritRatio         int             `json:"critRatio"`
		Target            string          `json:"target"`
		Type              string          `json:"type"`
		Flags             map[string]int  `json:"flags"`
		Boosts            map[string]int  `json:"boosts"`
		Status            string          `json:"status"`
		Volatile          string          `json:"volatileStatus"`
		Weather           string          `json:"weather"`
		Terrain           string          `json:"terrain"`
		SelfSwitch        json.RawMessage `json:"selfSwitch"`
		Heal              []int           `json:"heal"`
		Drain             []int           `json:"drain"`
		Recoil            []int           `json:"recoil"`
		PPEffect          ppEffectData    `json:"zpokemon"`
		StruggleRecoil    bool            `json:"struggleRecoil"`
		MultiHit          json.RawMessage `json:"multihit"`
		Self              effectData      `json:"self"`
		Secondary         effectData      `json:"secondary"`
		Secondaries       []effectData    `json:"secondaries"`
		ZMove             zMoveData       `json:"zMove"`
	}

	effectData struct {
		Chance   int            `json:"chance"`
		Boosts   map[string]int `json:"boosts"`
		Status   string         `json:"status"`
		Volatile string         `json:"volatileStatus"`
		Self     *effectData    `json:"self"`
	}

	generatedMove struct {
		ID                string
		Data              moveData
		Accuracy          int
		AlwaysHits        bool
		Effects           dexmoves.MoveEffects
		IgnoreAllImmunity bool
		IgnoreImmunity    []types.Type
	}
)

type ppEffectData struct {
	Drain         int   `json:"drain"`
	BasePowerByPP []int `json:"basePowerByPP"`
	RestoreAll    bool  `json:"restoreAll"`
	SelfFaint     bool  `json:"selfFaint"`
}

type zMoveData struct {
	BasePower int            `json:"basePower"`
	Boost     map[string]int `json:"boost"`
	Effect    string         `json:"effect"`
}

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

		generated.ID, generated.Data = id, item
		if len(item.IgnoreImmunity) > 0 {
			var ignoredAll bool
			if err = json.Unmarshal(item.IgnoreImmunity, &ignoredAll); err == nil {
				generated.IgnoreAllImmunity = ignoredAll
			} else {
				var ignoredTypes map[string]bool
				if err = json.Unmarshal(item.IgnoreImmunity, &ignoredTypes); err != nil {
					err = fmt.Errorf("decode ignored immunities for move %q: %w", id, err)
					return
				}

				for typeName, ignored := range ignoredTypes {
					if !ignored {
						continue
					}

					var element types.Type = types.Type(typeName)
					if !element.IsValid() {
						err = fmt.Errorf("move %q has invalid ignored immunity type %q", id, typeName)
						return
					}

					generated.IgnoreImmunity = append(generated.IgnoreImmunity, element)
				}
			}
		}

		slices.Sort(generated.IgnoreImmunity)
		if generated.Effects, err = decodeEffects(item); err != nil {
			err = fmt.Errorf("decode effects for move %q: %w", id, err)
			return
		}
		generated.Effects.BasePowerMode = basePowerMode(id, item.BasePowerCallback)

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
