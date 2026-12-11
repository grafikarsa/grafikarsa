package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// adminScopeUsersFixture builds two majors with one class each and a mix of
// users (students, a teacher, a student without class) used by the scoped
// ListUsers / ListKelas / dashboard tests.
type adminScopeUsersFixture struct {
	rpl, dkv                                *domain.Jurusan
	ta                                      *domain.TahunAjaran
	kelasRPL, kelasDKV                      *domain.Kelas
	siswaRPL, siswaDKV, guruRPL, tanpaKelas *domain.User
}

func setupAdminScopeUsersFixture(t *testing.T) (*AdminRepository, adminScopeUsersFixture) {
	t.Helper()

	db := setupAdminJurusanTestDB(t)
	require.NoError(t, db.AutoMigrate(&domain.Portfolio{}))
	repo := NewAdminRepository(db)

	f := adminScopeUsersFixture{
		rpl: &domain.Jurusan{BaseModel: domain.BaseModel{ID: uuid.New()}, Nama: "Rekayasa Perangkat Lunak", Kode: "RPL"},
		dkv: &domain.Jurusan{BaseModel: domain.BaseModel{ID: uuid.New()}, Nama: "Desain Komunikasi Visual", Kode: "DKV"},
	}
	require.NoError(t, db.Create(f.rpl).Error)
	require.NoError(t, db.Create(f.dkv).Error)

	f.ta = &domain.TahunAjaran{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunMulai: 2026, IsActive: true}
	require.NoError(t, db.Create(f.ta).Error)

	f.kelasRPL = &domain.Kelas{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunAjaranID: f.ta.ID, JurusanID: f.rpl.ID, Tingkat: 10, Rombel: "A", Nama: "X-RPL-A"}
	f.kelasDKV = &domain.Kelas{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunAjaranID: f.ta.ID, JurusanID: f.dkv.ID, Tingkat: 10, Rombel: "A", Nama: "X-DKV-A"}
	require.NoError(t, db.Create(f.kelasRPL).Error)
	require.NoError(t, db.Create(f.kelasDKV).Error)

	mkUser := func(name string, role domain.UserRole, kelasID *uuid.UUID) *domain.User {
		u := &domain.User{
			BaseModel:    domain.BaseModel{ID: uuid.New()},
			Username:     name,
			Email:        name + "@example.test",
			PasswordHash: "x",
			Nama:         name,
			Role:         role,
			KelasID:      kelasID,
			IsActive:     true,
		}
		require.NoError(t, db.Create(u).Error)
		return u
	}
	f.siswaRPL = mkUser("siswa_rpl", domain.RoleStudent, &f.kelasRPL.ID)
	f.siswaDKV = mkUser("siswa_dkv", domain.RoleStudent, &f.kelasDKV.ID)
	f.guruRPL = mkUser("guru_rpl", domain.RoleTeacher, &f.kelasRPL.ID)
	f.tanpaKelas = mkUser("tanpa_kelas", domain.RoleStudent, nil)

	return repo, f
}

func TestListUsersScopedToJurusan(t *testing.T) {
	repo, f := setupAdminScopeUsersFixture(t)

	users, total, err := repo.ListUsers("", nil, nil, nil, nil, &f.rpl.ID, 1, 20)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, f.siswaRPL.ID, users[0].ID)
	assert.EqualValues(t, 1, total)

	// Request filters cannot widen the scope.
	teacher := "teacher"
	users, total, err = repo.ListUsers("", &teacher, nil, &f.dkv.ID, nil, &f.rpl.ID, 1, 20)
	require.NoError(t, err)
	assert.Empty(t, users)
	assert.EqualValues(t, 0, total)

	// Global admins keep the old behaviour: everybody is visible.
	users, total, err = repo.ListUsers("", nil, nil, nil, nil, nil, 1, 20)
	require.NoError(t, err)
	assert.Len(t, users, 4)
	assert.EqualValues(t, 4, total)
}

func TestListKelasScopedToJurusan(t *testing.T) {
	repo, f := setupAdminScopeUsersFixture(t)

	kelas, total, err := repo.ListKelas(nil, nil, nil, &f.rpl.ID, 1, 20)
	require.NoError(t, err)
	require.Len(t, kelas, 1)
	assert.Equal(t, f.kelasRPL.ID, kelas[0].ID)
	assert.EqualValues(t, 1, total)

	// A different jurusan filter cannot widen the scope.
	kelas, total, err = repo.ListKelas(nil, &f.dkv.ID, nil, &f.rpl.ID, 1, 20)
	require.NoError(t, err)
	assert.Empty(t, kelas)
	assert.EqualValues(t, 0, total)

	kelas, total, err = repo.ListKelas(nil, nil, nil, nil, 1, 20)
	require.NoError(t, err)
	assert.Len(t, kelas, 2)
	assert.EqualValues(t, 2, total)
}

func TestDashboardStatsScopedToJurusan(t *testing.T) {
	repo, f := setupAdminScopeUsersFixture(t)

	// Portfolios: one published for RPL, one draft for DKV.
	db := repo.db
	require.NoError(t, db.Create(&domain.Portfolio{
		BaseModel: domain.BaseModel{ID: uuid.New()}, UserID: f.siswaRPL.ID,
		Judul: "Karya RPL", Slug: "karya-rpl", Status: domain.StatusPublished,
	}).Error)
	require.NoError(t, db.Create(&domain.Portfolio{
		BaseModel: domain.BaseModel{ID: uuid.New()}, UserID: f.siswaDKV.ID,
		Judul: "Karya DKV", Slug: "karya-dkv", Status: domain.StatusDraft,
	}).Error)

	total, students, alumni, admins, teachers, _, err := repo.GetUserStats(&f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.EqualValues(t, 1, students)
	assert.EqualValues(t, 0, alumni)
	assert.EqualValues(t, 0, admins)
	assert.EqualValues(t, 0, teachers)

	total, students, alumni, admins, teachers, _, err = repo.GetUserStats(nil)
	require.NoError(t, err)
	assert.EqualValues(t, 4, total)
	assert.EqualValues(t, 3, students)
	assert.EqualValues(t, 1, teachers)
	assert.EqualValues(t, 0, alumni)
	assert.EqualValues(t, 0, admins)

	kelasTotal, kelasActive, err := repo.GetKelasStats(&f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, kelasTotal)
	assert.EqualValues(t, 1, kelasActive)

	portfolioTotal, published, pending, draft, _, _, _, err := repo.GetPortfolioStats(&f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, portfolioTotal)
	assert.EqualValues(t, 1, published)
	assert.EqualValues(t, 0, pending)
	assert.EqualValues(t, 0, draft)

	portfolioTotal, _, _, draft, _, _, _, err = repo.GetPortfolioStats(nil)
	require.NoError(t, err)
	assert.EqualValues(t, 2, portfolioTotal)
	assert.EqualValues(t, 1, draft)

	recent, err := repo.GetRecentUsers(5, &f.rpl.ID)
	require.NoError(t, err)
	require.Len(t, recent, 1)
	assert.Equal(t, f.siswaRPL.ID, recent[0].ID)
}
