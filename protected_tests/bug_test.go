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
	// Source marker: BatchUpdateSort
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

func TestUpdateSortMovesParentWhenKeepParentEnabled(t *testing.T) {
	db := openDB(t, "bug005", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{})
	tr := tree("tree-5", "user-1", "tree")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	parent := node("parent-5", tr.ID, "parent", nil)
	child := node("child-5", tr.ID, "child", &parent.ID)
	if err := db.Create(&parent).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&child).Error; err != nil {
		t.Fatal(err)
	}
	svc := service.NewTreeService(repository.NewSkillTreeRepository(db), repository.NewNodeRepository(db), repository.NewLogRepository(db))
	if err := svc.UpdateSort([]dto.SortItem{{ID: child.ID, ParentID: nil, SortOrder: 3}}, "user-1", true); err != nil {
		t.Fatal(err)
	}
	got, err := repository.NewNodeRepository(db).FindByID(child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ParentID != nil {
		t.Fatalf("keep_parent prevented requested root move: parent_id=%v", *got.ParentID)
	}
	if got.SortOrder != 3 {
		t.Fatalf("sort order=%d", got.SortOrder)
	}
}
