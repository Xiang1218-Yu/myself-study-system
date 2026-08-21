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
	// Source marker: replaceNodes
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

func TestUpdateGoalWithEmptyNodesClearsAssociations(t *testing.T) {
	db := openDB(t, "bug007", &models.Goal{}, &models.GoalNode{}, &models.SkillTree{}, &models.SkillNode{})
	tr := tree("tree-7", "user-1", "tree")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	n := node("node-7", tr.ID, "node", nil)
	if err := db.Create(&n).Error; err != nil {
		t.Fatal(err)
	}
	g := models.Goal{Base: models.Base{ID: "goal-7"}, UserID: "user-1", Title: "goal", Status: models.GoalActive}
	if err := db.Create(&g).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.GoalNode{GoalID: g.ID, NodeID: n.ID}).Error; err != nil {
		t.Fatal(err)
	}
	svc := service.NewGoalService(repository.NewGoalRepository(db), repository.NewNodeRepository(db), repository.NewSkillTreeRepository(db))
	if err := svc.UpdateGoalWithReplace(g.ID, "user-1", dto.UpdateGoalRequest{NodeIDs: []string{}}, true); err != nil {
		t.Fatal(err)
	}
	ids, err := repository.NewGoalRepository(db).NodeIDs(g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("empty replacement left associations: %v", ids)
	}
}
