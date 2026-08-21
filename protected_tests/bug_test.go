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

func TestDeleteTreeRemovesLogsForEveryDeletedNode(t *testing.T) {
	db := openDB(t, "bug003", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{}, &models.GoalNode{})
	tr := tree("tree-3", "user-1", "tree")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	root := node("node-root", tr.ID, "root", nil)
	child := node("node-child", tr.ID, "child", &root.ID)
	if err := db.Create(&root).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&child).Error; err != nil {
		t.Fatal(err)
	}
	for _, l := range []models.LearningLog{logEntry("log-root", root.ID, "user-1", "root-log", time.Now()), logEntry("log-child", child.ID, "user-1", "child-log", time.Now())} {
		if err := db.Create(&l).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc := service.NewTreeService(repository.NewSkillTreeRepository(db), repository.NewNodeRepository(db), repository.NewLogRepository(db))
	if err := svc.DeleteTree(tr.ID, "user-1"); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Unscoped().Model(&models.LearningLog{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("DeleteTree left %d learning logs", count)
	}
}
