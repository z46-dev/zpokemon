package coverage

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

type catalogRecord struct {
	Name       string `json:"name"`
	Number     int    `json:"num"`
	Generation int    `json:"gen"`
}

type manifestSource struct {
	CatalogPath  string
	ManifestPath string
}

// TestCoverageManifestsMatchDexCatalogs prevents ability and item entries from going untracked.
func TestCoverageManifestsMatchDexCatalogs(t *testing.T) {
	var sources []manifestSource = []manifestSource{
		{CatalogPath: filepath.Join("..", "..", "..", "dex", "abilities", "data", "abilities.json"), ManifestPath: filepath.Join("..", "..", "..", "docs", "ability-coverage.csv")},
		{CatalogPath: filepath.Join("..", "..", "..", "dex", "items", "data", "items.json"), ManifestPath: filepath.Join("..", "..", "..", "docs", "item-coverage.csv")},
	}

	for _, source := range sources {
		var (
			catalog     map[string]catalogRecord
			catalogData []byte
			err         error
		)

		if catalogData, err = os.ReadFile(source.CatalogPath); !assert.NoError(t, err, source.CatalogPath) {
			continue
		}

		if err = json.Unmarshal(catalogData, &catalog); !assert.NoError(t, err, source.CatalogPath) {
			continue
		}

		var manifestFile *os.File
		if manifestFile, err = os.Open(source.ManifestPath); !assert.NoError(t, err, source.ManifestPath) {
			continue
		}

		var (
			rows   [][]string
			reader *csv.Reader = csv.NewReader(manifestFile)
		)

		if rows, err = reader.ReadAll(); !assert.NoError(t, err, source.ManifestPath) {
			manifestFile.Close()
			continue
		}

		assert.NoError(t, manifestFile.Close())

		if !assert.NotEmpty(t, rows, source.ManifestPath) {
			continue
		}

		assert.Equal(t, "ID", rows[0][0], source.ManifestPath)

		var manifestIDs map[string]struct{} = make(map[string]struct{}, len(rows)-1)
		for _, row := range rows[1:] {
			if !assert.NotEmpty(t, row) {
				continue
			}

			if _, exists := manifestIDs[row[0]]; !assert.False(t, exists, fmt.Sprintf("duplicate ID %q in %s", row[0], source.ManifestPath)) {
				continue
			}

			manifestIDs[row[0]] = struct{}{}
			assert.Contains(t, catalog, row[0], source.ManifestPath)
		}

		assert.Len(t, manifestIDs, len(catalog), source.ManifestPath)
		for id := range catalog {
			assert.Contains(t, manifestIDs, id, source.ManifestPath)
		}
	}
}
