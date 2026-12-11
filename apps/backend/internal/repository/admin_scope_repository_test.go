package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminScopeMembership(t *testing.T) {
	db := setupAdminJurusanTestDB(t)
	require.NoError(t, db.AutoMigrate(&domain.Portfolio{}))
	repo := NewAdminRepository(db)

	rpl := &domain.Jurusan{BaseModel: domain.BaseModel{ID: uuid.New()}, Nama: "Rekayasa Perangkat Lunak", Kode: "RPL"}
	dkv := &domain.Jurusan{BaseModel: domain.BaseModel{ID: uuid.New()}, Nama: "Desain Komunikasi Visual", Kode: "DKV"}
	require.NoError(t, db.Create(rpl).Error)
	require.NoError(t, db.Create(dkv).Error)
	ta := &domain.TahunAjaran{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunMulai: 2026, IsActive: true}
	require.NoError(t, db.Create(ta).Error)
	kRPL := &domain.Kelas{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunAjaranID: ta.ID, JurusanID: rpl.ID, Tingkat: 10, Rombel: "A", Nama: "X-RPL-A"}
	kDKV := &domain.Kelas{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunAjaranID: ta.ID, JurusanID: dkv.ID, Tingkat: 10, Rombel: "A", Nama: "X-DKV-A"}
	require.NoError(t, db.Create(kRPL).Error)
	require.NoError(t, db.Create(kDKV).Error)

	mkUser := func(name string, kelasID *uuid.UUID) *domain.User {
		u := &domain.User{BaseModel: domain.BaseModel{ID: uuid.New()}, Username: name, Email: name + "@example.test",
			PasswordHash: "x", Nama: name, Role: domain.RoleStudent, KelasID: kelasID, IsActive: true}
		require.NoError(t, db.Create(u).Error)
		return u
	}
	siswaRPL := mkUser("siswa_rpl", &kRPL.ID)
	siswaDKV := mkUser("siswa_dkv", &kDKV.ID)
	tanpaKelas := mkUser("tanpa_kelas", nil)

	p := &domain.Portfolio{BaseModel: domain.BaseModel{ID: uuid.New()}, UserID: siswaRPL.ID, Judul: "Karya", Slug: "karya", Status: domain.PortfolioStatus("draft")}
	require.NoError(t, db.Create(p).Error)

	ok, err := repo.UserInJurusan(siswaRPL.ID, rpl.ID)
	require.NoError(t, err)
	assert.True(t, ok)
	ok, _ = repo.UserInJurusan(siswaDKV.ID, rpl.ID)
	assert.False(t, ok)
	ok, _ = repo.UserInJurusan(tanpaKelas.ID, rpl.ID)
	assert.False(t, ok)

	ok, _ = repo.PortfolioInJurusan(p.ID, rpl.ID)
	assert.True(t, ok)
	ok, _ = repo.PortfolioInJurusan(p.ID, dkv.ID)
	assert.False(t, ok)

	ok, _ = repo.KelasInJurusan(kRPL.ID, rpl.ID)
	assert.True(t, ok)
	ok, _ = repo.KelasInJurusan(kDKV.ID, rpl.ID)
	assert.False(t, ok)

	var n int64
	require.NoError(t, db.Model(&domain.User{}).Scopes(ScopeUsersToJurusan(rpl.ID)).Count(&n).Error)
	assert.EqualValues(t, 1, n)
}
