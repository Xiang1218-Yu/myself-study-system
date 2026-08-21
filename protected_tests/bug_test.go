package protected_tests

import (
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

func TestStatsRejectsTreeOwnedByAnotherUser(t *testing.T) {
	db := openDB(t, "bug004", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{})
	tr := tree("tree-4", "user-2", "private")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	n := node("node-4", tr.ID, "private-node", nil)
	if err := db.Create(&n).Error; err != nil {
		t.Fatal(err)
	}
	svc := service.NewStatsService(repository.NewSkillTreeRepository(db), repository.NewNodeRepository(db), repository.NewLogRepository(db))
	if _, err := svc.Stats(tr.ID, "user-1"); err == nil {
		t.Fatal("Stats allowed an unauthorized tree")
	}
}
