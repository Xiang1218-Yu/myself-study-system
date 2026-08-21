package protected_tests

import (
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"strings"
	"testing"
	"time"
)

func openDB(t *testing.T, name string, tables ...interface{}) *gorm.DB {
	// Source marker: ListByTree
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+name+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(tables...); err != nil {
		t.Fatal(err)
	}
	return db
}

func tree(id, user, name string) models.SkillTree {
	return models.SkillTree{Base: models.Base{ID: id}, UserID: user, Name: name}
}
func node(id, treeID, name string, parent *string) models.SkillNode {
	return models.SkillNode{Base: models.Base{ID: id}, TreeID: treeID, ParentID: parent, Name: name, Status: models.StatusNotStarted}
}
func logEntry(id, nodeID, user, content string, at time.Time) models.LearningLog {
	return models.LearningLog{Base: models.Base{ID: id, CreatedAt: at}, NodeID: nodeID, UserID: user, Hours: 1, Content: content}
}

func TestEmptyTreeMarkdownExportDoesNotReadGlobalLogs(t *testing.T) {
	db := openDB(t, "bug008", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{})
	empty := tree("tree-empty", "user-1", "empty")
	other := tree("tree-other", "user-1", "other")
	if err := db.Create(&empty).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	n := node("node-other", other.ID, "other-node", nil)
	if err := db.Create(&n).Error; err != nil {
		t.Fatal(err)
	}
	l := logEntry("log-other", n.ID, "user-1", "must-not-leak", time.Now())
	if err := db.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	tr := repository.NewSkillTreeRepository(db)
	nr := repository.NewNodeRepository(db)
	lr := repository.NewLogRepository(db)
	svc := service.NewExportService(tr, nr, lr, nil)
	out, err := svc.ExportLogsMarkdown(empty.ID, "user-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "记录总数：0") || strings.Contains(out, "must-not-leak") {
		t.Fatalf("empty export leaked logs: %s", out)
	}
}
