package evm

import (
	"path/filepath"

	"lux.network/database/manager"
	"lux.network/geth/core/rawdb"
	"lux.network/geth/ethdb"
)

// openSourceDatabase opens a source database for import operations
func openSourceDatabase(dataPath string) (ethdb.Database, error) {
	// Open the source database using lux.network/database (pebbledb build tag).
	db, err := manager.NewManager("", nil).New(&manager.Config{
		Type:     "pebbledb",
		Path:     dataPath,
		ReadOnly: true,
	})
	if err != nil {
		return nil, err
	}

	// Wrap with rawdb for higher-level access
	// The ancient data is stored in a subdirectory of the chaindata directory
	ancientPath := filepath.Join(dataPath, "ancient")
	sourceDB, err := rawdb.Open(&ethdbAdapter{db: db}, rawdb.OpenOptions{
		ReadOnly: true,
		Ancient:  ancientPath,
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return sourceDB, nil
}
