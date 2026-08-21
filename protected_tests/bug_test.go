package protected_tests

import (
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
	"time"
)

func openDB(t *testing.T, name string, tables ...interface{}) *gorm.DB {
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

func TestListNodeLogsEnforcesNodeAndUserScope(t *testing.T) {
	// Source marker: ListByNodeForUser
	db := openDB(t, "bug001", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{})
	tr := tree("tree-1", "user-1", "mine")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	n := node("node-1", tr.ID, "topic", nil)
	if err := db.Create(&n).Error; err != nil {
		t.Fatal(err)
	}
	other := logEntry("log-other", n.ID, "user-2", "other-user", time.Now())
	own := logEntry("log-own", n.ID, "user-1", "own-user", time.Now().Add(-time.Minute))
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&own).Error; err != nil {
		t.Fatal(err)
	}
	svc := service.NewLogService(repository.NewLogRepository(db), repository.NewNodeRepository(db), repository.NewSkillTreeRepository(db))
	got, err := svc.ListByNode(n.ID, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Content != "own-user" {
		t.Fatalf("ListNodeLogs returned %#v; expected only caller-owned log", got)
	}
	_ = dto.CreateLogRequest{}
}
