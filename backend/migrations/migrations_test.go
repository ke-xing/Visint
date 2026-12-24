package migrations

import (
	"backend/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
	"testing"
)

// Use ONLY a disposable empty database. Never use DATABASE_URL implicitly.
func TestPostgresLifecycle(t *testing.T) {
	dsn := os.Getenv("VISINT_EMPTY_TEST_DB")
	if dsn == "" {
		t.Skip("set VISINT_EMPTY_TEST_DB for a disposable database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var tables int
	if err := db.Raw("SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()").Scan(&tables).Error; err != nil || tables != 0 {
		t.Fatal("integration test requires an empty schema", err)
	}
	for i := 0; i < 2; i++ {
		if err := Apply(db); err != nil {
			t.Fatal(err)
		}
	}
	if err := Check(db); err != nil {
		t.Fatal(err)
	}
	for _, m := range []interface{}{&model.Project{}, &model.News{}, &model.Gradua{}, &model.Composition{}, &model.Teacher{}, &model.Student{}, &model.Award{}, &model.TeachAward{}} {
		if err := db.Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	var p model.Project
	if err := db.First(&p).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&p).Update("name", "fixture").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&p).Error; err != nil {
		t.Fatal(err)
	}
	var revisions int
	if err := db.Raw("SELECT count(*) FROM visint_content_history WHERE entity='projects' AND record_id=?", p.ID).Scan(&revisions).Error; err != nil || revisions != 3 {
		t.Fatal("unexpected history count", revisions, err)
	}
}
