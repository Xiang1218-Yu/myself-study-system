package protected_tests

import (
	"fmt"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
	"time"
)

func openDB(t *testing.T, name string, tables ...interface{}) *gorm.DB {
	// Source marker: TimelineByNodes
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

func TestStatsUsesDefaultWindowAndAscendingTimeline(t *testing.T) {
	db := openDB(t, "bug009", &models.SkillTree{}, &models.SkillNode{}, &models.LearningLog{})
	tr := tree("tree-9", "user-1", "tree")
	if err := db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	n := node("node-9", tr.ID, "node", nil)
	if err := db.Create(&n).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	dates := []time.Time{now.AddDate(0, 0, -2), now.AddDate(0, 0, -1)}
	for i, d := range dates {
		l := logEntry(fmt.Sprintf("log-9-%d", i), n.ID, "user-1", fmt.Sprintf("day-%d", i), d)
		if err := db.Create(&l).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc := service.NewStatsService(repository.NewSkillTreeRepository(db), repository.NewNodeRepository(db), repository.NewLogRepository(db))
	stats, err := svc.Stats(tr.ID, "user-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Timeline) != 2 {
		t.Fatalf("default timeline length=%d, expected two recent days", len(stats.Timeline))
	}
	if stats.Timeline[0].Date > stats.Timeline[1].Date {
		t.Fatalf("timeline not ascending: %#v", stats.Timeline)
	}
}
