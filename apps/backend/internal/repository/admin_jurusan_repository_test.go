package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupAdminJurusanTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(
		&domain.Jurusan{},
		&domain.TahunAjaran{},
		&domain.Kelas{},
		&domain.User{},
		&domain.AdminAuditLog{},
	))

	return db
}

func TestAdminScopeSetAndClear(t *testing.T) {
	db := setupAdminJurusanTestDB(t)
	repo := NewAdminRepository(db)

	jurusan := &domain.Jurusan{
		BaseModel: domain.BaseModel{ID: uuid.New()},
		Nama:      "Rekayasa Perangkat Lunak",
		Kode:      "RPL",
	}
	require.NoError(t, db.Create(jurusan).Error)

	user := &domain.User{
		BaseModel:    domain.BaseModel{ID: uuid.New()},
		Username:     "admin_jurusan_test",
		Email:        "admin_jurusan_test@example.test",
		PasswordHash: "hash",
		Nama:         "Admin Jurusan Test",
		Role:         domain.RoleTeacher,
		IsActive:     true,
	}
	require.NoError(t, db.Create(user).Error)

	require.NoError(t, repo.SetAdminScope(user.ID, &jurusan.ID))
	scope, err := repo.GetAdminScope(user.ID)
	require.NoError(t, err)
	require.NotNil(t, scope)
	assert.Equal(t, jurusan.ID, *scope)

	require.NoError(t, repo.SetAdminScope(user.ID, nil))
	scope, err = repo.GetAdminScope(user.ID)
	require.NoError(t, err)
	assert.Nil(t, scope)
}

func TestCreateAuditLogGeneratesID(t *testing.T) {
	db := setupAdminJurusanTestDB(t)
	repo := NewAdminRepository(db)

	entry := &domain.AdminAuditLog{
		Action:     "admin_scope.update",
		TargetType: "user",
		Metadata:   domain.JSONB{"action": "set"},
	}
	require.NoError(t, repo.CreateAuditLog(entry))
	assert.NotEqual(t, uuid.Nil, entry.ID)

	var count int64
	require.NoError(t, db.Model(&domain.AdminAuditLog{}).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}
