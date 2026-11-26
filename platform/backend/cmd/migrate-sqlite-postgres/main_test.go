package main

import (
	"os"
	"sync"
	"testing"

	"yingce/backend/internal/database"
	"yingce/backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestMigrationListCoversSchemaModels(t *testing.T) {
	want := make(map[string]bool, len(database.Models()))
	cache := &sync.Map{}
	for _, value := range database.Models() {
		parsed, err := schema.Parse(value, cache, schema.NamingStrategy{})
		if err != nil {
			t.Fatal(err)
		}
		want[parsed.Table] = false
	}
	for _, migration := range migrations() {
		if _, exists := want[migration.name]; !exists {
			t.Fatalf("migration list contains unknown table %q", migration.name)
		}
		if want[migration.name] {
			t.Fatalf("migration list contains duplicate table %q", migration.name)
		}
		want[migration.name] = true
	}
	for table, covered := range want {
		if !covered {
			t.Errorf("migration list is missing table %q", table)
		}
	}
}

func TestCanvasHistoryCompositeKeyMigration(t *testing.T) {
	source, err := database.Open(database.Config{Driver: "sqlite", DSN: "file:history-migration-source?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	target, err := database.Open(database.Config{Driver: "sqlite", DSN: "file:history-migration-target?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range []*gorm.DB{source, target} {
		if err := db.AutoMigrate(&model.Resource{}, &model.CanvasSnapshotResource{}); err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&model.Resource{ID: "resource"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	refs := []model.CanvasSnapshotResource{{SnapshotID: "b", ResourceID: "resource"}, {SnapshotID: "a", ResourceID: "resource"}}
	if err := source.Create(&refs).Error; err != nil {
		t.Fatal(err)
	}
	count, err := migrateTable[model.CanvasSnapshotResource]("canvas_snapshot_resources").run(source, target, true)
	if err != nil || count != 2 {
		t.Fatalf("history refs not copied/verified: %d %v", count, err)
	}
}

func TestMigrationDependencyOrder(t *testing.T) {
	positions := make(map[string]int)
	for i, migration := range migrations() {
		positions[migration.name] = i
	}
	for _, dependency := range [][2]string{
		{"channel_websites", "model_channels"},
		{"model_channels", "channel_catalog_snapshots"},
		{"channel_websites", "channel_protocol_selections"},
		{"channel_models", "channel_protocol_selections"},
		{"users", "channel_protocol_selections"},
		{"users", "mcp_connection_grants"},
		{"mcp_connections", "mcp_connection_grants"},
		{"users", "mcp_storage_usages"},
		{"users", "agent_storage_usages"},
	} {
		parent, parentFound := positions[dependency[0]]
		child, childFound := positions[dependency[1]]
		if !parentFound || !childFound || parent >= child {
			t.Errorf("migration must copy %s before %s", dependency[0], dependency[1])
		}
	}
}

func TestIDSequenceMigrationUpdatesFreshSchemaDefaults(t *testing.T) {
	source, err := database.Open(database.Config{Driver: "sqlite", DSN: "file:sequence-migration-source?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	target, err := database.Open(database.Config{Driver: "sqlite", DSN: "file:sequence-migration-target?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range []*gorm.DB{source, target} {
		if err := db.AutoMigrate(&model.IDSequence{}); err != nil {
			t.Fatal(err)
		}
	}
	if err := source.Create(&model.IDSequence{Name: "id:CHANNEL", Value: 37}).Error; err != nil {
		t.Fatal(err)
	}
	if err := target.Create(&model.IDSequence{Name: "id:CHANNEL", Value: 0}).Error; err != nil {
		t.Fatal(err)
	}

	var sequenceMigration *tableMigration
	for _, migration := range migrations() {
		if migration.name == "id_sequences" {
			copy := migration
			sequenceMigration = &copy
			break
		}
	}
	if sequenceMigration == nil {
		t.Fatal("id_sequences migration is missing")
	}
	if _, err := sequenceMigration.run(source, target, true); err != nil {
		t.Fatalf("id sequence migration failed: %v", err)
	}

	var stored model.IDSequence
	if err := target.First(&stored, "name = ?", "id:CHANNEL").Error; err != nil {
		t.Fatal(err)
	}
	if stored.Value != 37 {
		t.Fatalf("sequence value = %d, want 37", stored.Value)
	}
}

func TestIDSequenceMigrationUpdatesFreshPostgresSchemaDefaults(t *testing.T) {
	sourceURL := os.Getenv("TEST_POSTGRES_MIGRATION_SOURCE_URL")
	targetURL := os.Getenv("TEST_POSTGRES_MIGRATION_TARGET_URL")
	if sourceURL == "" || targetURL == "" {
		t.Skip("PostgreSQL migration URLs are not configured")
	}
	source, err := database.Open(database.Config{Driver: "postgres", DSN: sourceURL})
	if err != nil {
		t.Fatal(err)
	}
	target, err := database.Open(database.Config{Driver: "postgres", DSN: targetURL})
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range []*gorm.DB{source, target} {
		if err := db.AutoMigrate(&model.IDSequence{}); err != nil {
			t.Fatal(err)
		}
		if err := db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.IDSequence{}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := source.Create(&model.IDSequence{Name: "id:CHANNEL", Value: 37}).Error; err != nil {
		t.Fatal(err)
	}
	if err := target.Create(&model.IDSequence{Name: "id:CHANNEL", Value: 0}).Error; err != nil {
		t.Fatal(err)
	}

	var sequenceMigration *tableMigration
	for _, migration := range migrations() {
		if migration.name == "id_sequences" {
			copy := migration
			sequenceMigration = &copy
			break
		}
	}
	if sequenceMigration == nil {
		t.Fatal("id_sequences migration is missing")
	}
	if _, err := sequenceMigration.run(source, target, true); err != nil {
		t.Fatalf("id sequence migration failed: %v", err)
	}

	var stored model.IDSequence
	if err := target.First(&stored, "name = ?", "id:CHANNEL").Error; err != nil {
		t.Fatal(err)
	}
	if stored.Value != 37 {
		t.Fatalf("sequence value = %d, want 37", stored.Value)
	}
}

func TestFreshMigrationReplacesSchemaSeededRows(t *testing.T) {
	sourceURL := os.Getenv("TEST_POSTGRES_MIGRATION_SOURCE_URL")
	targetURL := os.Getenv("TEST_POSTGRES_MIGRATION_TARGET_URL")
	if sourceURL == "" || targetURL == "" {
		t.Skip("PostgreSQL migration URLs are not configured")
	}
	source, err := database.Open(database.Config{Driver: "postgres", DSN: sourceURL})
	if err != nil {
		t.Fatal(err)
	}
	target, err := database.Open(database.Config{Driver: "postgres", DSN: targetURL})
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range []*gorm.DB{source, target} {
		if err := db.AutoMigrate(&model.MCPServerTemplate{}); err != nil {
			t.Fatal(err)
		}
		if err := db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.MCPServerTemplate{}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := source.Create(&model.MCPServerTemplate{ID: "template-1", Definition: `{"source":true}`}).Error; err != nil {
		t.Fatal(err)
	}
	if err := target.Create(&model.MCPServerTemplate{ID: "template-1", Definition: `{"source":false}`}).Error; err != nil {
		t.Fatal(err)
	}

	var templateMigration *tableMigration
	for _, migration := range migrations() {
		if migration.name == "mcp_server_templates" {
			copy := migration
			templateMigration = &copy
			break
		}
	}
	if templateMigration == nil {
		t.Fatal("mcp_server_templates migration is missing")
	}
	if _, err := templateMigration.run(source, target, true); err != nil {
		t.Fatalf("seeded table migration failed: %v", err)
	}

	var stored model.MCPServerTemplate
	if err := target.First(&stored, "id = ?", "template-1").Error; err != nil {
		t.Fatal(err)
	}
	if stored.Definition != `{"source":true}` {
		t.Fatalf("definition = %q", stored.Definition)
	}
}
