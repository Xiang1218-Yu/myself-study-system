package protected_tests

import (
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
	"time"
)

func openDB(t *testing.T, name string, tables ...interface{}) *gorm.DB {
	// Source marker: GenerateWithExpiry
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

func TestLoginSessionHoursProducesUsableToken(t *testing.T) {
	db := openDB(t, "bug006", &models.User{})
	hash, err := utils.HashPassword("secret-pass")
	if err != nil {
		t.Fatal(err)
	}
	u := models.User{Base: models.Base{ID: "user-6"}, Email: "u6@example.com", PasswordHash: hash, Name: "u6"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	jwtm := utils.NewJWTManager("secret", 24, "test")
	svc := service.NewAuthService(repository.NewUserRepository(db), jwtm)
	resp, err := svc.Login(dto.LoginRequest{Email: u.Email, Password: "secret-pass", SessionHours: 2})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := jwtm.Parse(resp.Token)
	if err != nil {
		t.Fatalf("custom session token was unusable: %v", err)
	}
	if claims.ExpiresAt == nil || time.Until(claims.ExpiresAt.Time) < time.Hour {
		t.Fatalf("token expiry=%v, expected roughly two hours", claims.ExpiresAt)
	}
}
