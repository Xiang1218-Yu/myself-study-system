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
	// Source marker: BuildWithDepth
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

func TestGetTreeReturnsDeepNodesByDefault(t *testing.T) {
	db := openDB(t, "bug010", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{})
	tr := tree("tree-10", "user-1", "tree")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	root := node("root-10", tr.ID, "root", nil)
	child := node("child-10", tr.ID, "child", &root.ID)
	grand := node("grand-10", tr.ID, "grand", &child.ID)
	for _, n := range []*models.SkillNode{&root, &child, &grand} {
		if err := db.Create(n).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc := service.NewTreeService(repository.NewSkillTreeRepository(db), repository.NewNodeRepository(db), repository.NewLogRepository(db))
	_, nodes, err := svc.GetTree(tr.ID, "user-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || len(nodes[0].Children) != 1 || len(nodes[0].Children[0].Children) != 1 {
		t.Fatalf("deep nodes were truncated: %#v", nodes)
	}
}
