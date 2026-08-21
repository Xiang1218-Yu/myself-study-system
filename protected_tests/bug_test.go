package protected_tests

import (
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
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

func TestGoalListIsScopedToUser(t *testing.T) {
	db := openDB(t, "bug002", &models.Goal{})
	rows := []models.Goal{
		{Base: models.Base{ID: "goal-own"}, UserID: "user-1", Title: "mine", Status: models.GoalActive},
		{Base: models.Base{ID: "goal-other-active"}, UserID: "user-2", Title: "leak", Status: models.GoalActive},
		{Base: models.Base{ID: "goal-other-done"}, UserID: "user-2", Title: "done", Status: models.GoalCompleted},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	got, err := repository.NewGoalRepository(db).ListByUser("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "goal-own" {
		t.Fatalf("ListByUser returned %#v; expected only user-1 goals", got)
	}
}
