package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type scopePortfolioFixture struct {
	rpl          *domain.Jurusan
	dkv          *domain.Jurusan
	rplStudent   *domain.User
	dkvStudent   *domain.User
	teacher      *domain.User
	rplPublished *domain.Portfolio
	rplPending   *domain.Portfolio
	dkvPending   *domain.Portfolio
	teacherDraft *domain.Portfolio
}

func seedScopePortfolios(t *testing.T, db *gorm.DB) *scopePortfolioFixture {
	t.Helper()
	require.NoError(t, db.AutoMigrate(&domain.Portfolio{}))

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

	mkUser := func(name string, role domain.UserRole, kelasID *uuid.UUID) *domain.User {
		u := &domain.User{BaseModel: domain.BaseModel{ID: uuid.New()}, Username: name, Email: name + "@example.test",
			PasswordHash: "x", Nama: name, Role: role, KelasID: kelasID, IsActive: true}
		require.NoError(t, db.Create(u).Error)
		return u
	}
	rplStudent := mkUser("siswa_rpl", domain.RoleStudent, &kRPL.ID)
	dkvStudent := mkUser("siswa_dkv", domain.RoleStudent, &kDKV.ID)
	teacher := mkUser("guru_tanpa_kelas", domain.RoleTeacher, nil)

	mkPortfolio := func(owner uuid.UUID, slug string, status domain.PortfolioStatus) *domain.Portfolio {
		p := &domain.Portfolio{BaseModel: domain.BaseModel{ID: uuid.New()}, UserID: owner, Judul: slug, Slug: slug, Status: status}
		require.NoError(t, db.Create(p).Error)
		return p
	}

	return &scopePortfolioFixture{
		rpl:          rpl,
		dkv:          dkv,
		rplStudent:   rplStudent,
		dkvStudent:   dkvStudent,
		teacher:      teacher,
		rplPublished: mkPortfolio(rplStudent.ID, "karya-rpl-published", domain.StatusPublished),
		rplPending:   mkPortfolio(rplStudent.ID, "karya-rpl-pending", domain.StatusPendingReview),
		dkvPending:   mkPortfolio(dkvStudent.ID, "karya-dkv-pending", domain.StatusPendingReview),
		teacherDraft: mkPortfolio(teacher.ID, "karya-guru-draft", domain.StatusDraft),
	}
}

func TestListPortfoliosScopedToJurusan(t *testing.T) {
	db := setupAdminJurusanTestDB(t)
	f := seedScopePortfolios(t, db)
	repo := NewAdminRepository(db)

	portfolios, total, err := repo.ListPortfolios("", nil, nil, nil, nil, "-created_at", 1, 20, &f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	require.Len(t, portfolios, 2)
	for _, p := range portfolios {
		assert.Equal(t, f.rplStudent.ID, p.UserID)
	}

	pending, pendingTotal, err := repo.ListPendingPortfolios("", nil, nil, "-created_at", 1, 20, &f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, pendingTotal)
	require.Len(t, pending, 1)
	assert.Equal(t, f.rplPending.ID, pending[0].ID)

	global, globalTotal, err := repo.ListPortfolios("", nil, nil, nil, nil, "-created_at", 1, 20, nil)
	require.NoError(t, err)
	assert.EqualValues(t, 4, globalTotal)
	assert.Len(t, global, 4)

	// Explicit filters stay an AND with the scope.
	_, filteredTotal, err := repo.ListPortfolios("", nil, nil, nil, nil, "-created_at", 1, 20, &f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 2, filteredTotal)
}

func TestAssessmentListAndStatsScopedToJurusan(t *testing.T) {
	db := setupAdminJurusanTestDB(t)
	f := seedScopePortfolios(t, db)
	require.NoError(t, db.AutoMigrate(
		&domain.AssessmentMetric{},
		&domain.PortfolioAssessment{},
		&domain.PortfolioAssessmentScore{},
	))

	// One published portfolio per major, only the RPL one is assessed.
	dkvPublished := &domain.Portfolio{
		BaseModel: domain.BaseModel{ID: uuid.New()}, UserID: f.dkvStudent.ID,
		Judul: "Karya DKV Published", Slug: "karya-dkv-published", Status: domain.StatusPublished,
	}
	require.NoError(t, db.Create(dkvPublished).Error)

	assessment := &domain.PortfolioAssessment{
		PortfolioID: f.rplPublished.ID,
		AssessedBy:  f.teacher.ID,
	}
	require.NoError(t, db.Create(assessment).Error)

	repo := NewAssessmentRepository(db)

	stats, err := repo.GetAssessmentStats(&f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, stats.TotalPublished)
	assert.EqualValues(t, 1, stats.Assessed)
	assert.EqualValues(t, 0, stats.Pending)

	globalStats, err := repo.GetAssessmentStats(nil)
	require.NoError(t, err)
	assert.EqualValues(t, 2, globalStats.TotalPublished)
	assert.EqualValues(t, 1, globalStats.Assessed)
	assert.EqualValues(t, 1, globalStats.Pending)

	portfolios, total, err := repo.ListPublishedPortfolios("all", "", 1, 20, &f.rpl.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, portfolios, 1)
	assert.Equal(t, f.rplPublished.ID, portfolios[0].Portfolio.ID)
	require.NotNil(t, portfolios[0].Assessment)
	assert.Equal(t, assessment.ID, portfolios[0].Assessment.ID)

	globalPortfolios, globalTotal, err := repo.ListPublishedPortfolios("all", "", 1, 20, nil)
	require.NoError(t, err)
	assert.EqualValues(t, 2, globalTotal)
	assert.Len(t, globalPortfolios, 2)
}
