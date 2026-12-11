package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/domain"
	"github.com/grafikarsa/backend/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupHandlerScopeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&domain.Jurusan{},
		&domain.TahunAjaran{},
		&domain.Kelas{},
		&domain.User{},
		&domain.Tag{},
		&domain.Series{},
		&domain.Portfolio{},
		&domain.PortfolioTag{},
		&domain.ContentBlock{},
		&domain.AssessmentMetric{},
		&domain.PortfolioAssessment{},
		&domain.PortfolioAssessmentScore{},
		&domain.AdminAuditLog{},
	))
	return db
}

type handlerScopeFixture struct {
	rpl          *domain.Jurusan
	dkv          *domain.Jurusan
	scopedAdmin  *domain.User
	globalAdmin  *domain.User
	moderator    *domain.User
	rplStudent   *domain.User
	dkvStudent   *domain.User
	rplPublished *domain.Portfolio
	dkvPublished *domain.Portfolio
	rplPending   *domain.Portfolio
	dkvPending   *domain.Portfolio
	rplBlock     *domain.ContentBlock
	dkvBlock     *domain.ContentBlock
}

func seedHandlerScopeFixture(t *testing.T, db *gorm.DB) *handlerScopeFixture {
	t.Helper()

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

	mkUser := func(name string, role domain.UserRole, kelasID, scopeID *uuid.UUID) *domain.User {
		u := &domain.User{BaseModel: domain.BaseModel{ID: uuid.New()}, Username: name, Email: name + "@example.test",
			PasswordHash: "x", Nama: name, Role: role, KelasID: kelasID, AdminScopeJurusanID: scopeID, IsActive: true}
		require.NoError(t, db.Create(u).Error)
		return u
	}
	scopedAdmin := mkUser("admin_jurusan_rpl", domain.RoleTeacher, nil, &rpl.ID)
	globalAdmin := mkUser("admin_global", domain.RoleAdmin, nil, nil)
	moderator := mkUser("moderator_konten", domain.RoleTeacher, nil, nil)
	rplStudent := mkUser("siswa_rpl", domain.RoleStudent, &kRPL.ID, nil)
	dkvStudent := mkUser("siswa_dkv", domain.RoleStudent, &kDKV.ID, nil)

	mkPortfolio := func(owner uuid.UUID, slug string, status domain.PortfolioStatus) *domain.Portfolio {
		p := &domain.Portfolio{BaseModel: domain.BaseModel{ID: uuid.New()}, UserID: owner, Judul: slug, Slug: slug, Status: status}
		require.NoError(t, db.Create(p).Error)
		return p
	}
	rplPublished := mkPortfolio(rplStudent.ID, "karya-rpl-published", domain.StatusPublished)
	dkvPublished := mkPortfolio(dkvStudent.ID, "karya-dkv-published", domain.StatusPublished)
	rplPending := mkPortfolio(rplStudent.ID, "karya-rpl-pending", domain.StatusPendingReview)
	dkvPending := mkPortfolio(dkvStudent.ID, "karya-dkv-pending", domain.StatusPendingReview)

	mkBlock := func(portfolioID uuid.UUID) *domain.ContentBlock {
		b := &domain.ContentBlock{
			ID: uuid.New(), PortfolioID: portfolioID, BlockType: domain.BlockText, BlockOrder: 1,
			Payload: domain.JSONB{"content": "awal"},
		}
		require.NoError(t, db.Create(b).Error)
		return b
	}

	return &handlerScopeFixture{
		rpl:          rpl,
		dkv:          dkv,
		scopedAdmin:  scopedAdmin,
		globalAdmin:  globalAdmin,
		moderator:    moderator,
		rplStudent:   rplStudent,
		dkvStudent:   dkvStudent,
		rplPublished: rplPublished,
		dkvPublished: dkvPublished,
		rplPending:   rplPending,
		dkvPending:   dkvPending,
		rplBlock:     mkBlock(rplPublished.ID),
		dkvBlock:     mkBlock(dkvPublished.ID),
	}
}

func newScopeTestApp(actorID uuid.UUID, role string, scope *uuid.UUID, capabilities []string, setup func(*fiber.App)) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("userID", actorID)
		c.Locals("userRole", role)
		c.Locals("adminScopeJurusanID", scope)
		c.Locals("userCapabilities", capabilities)
		return c.Next()
	})
	setup(app)
	return app
}

func doScopeRequest(t *testing.T, app *fiber.App, method, path, body string) *http.Response {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp
}

func TestApprovePortfolioAdminJurusanScope(t *testing.T) {
	cases := []struct {
		name      string
		actor     func(*handlerScopeFixture) *domain.User
		role      string
		scope     func(*handlerScopeFixture) *uuid.UUID
		portfolio func(*handlerScopeFixture) *domain.Portfolio
		want      int
	}{
		{
			name:      "scoped admin cannot approve other major",
			actor:     func(f *handlerScopeFixture) *domain.User { return f.scopedAdmin },
			role:      string(domain.RoleTeacher),
			scope:     func(f *handlerScopeFixture) *uuid.UUID { return &f.rpl.ID },
			portfolio: func(f *handlerScopeFixture) *domain.Portfolio { return f.dkvPending },
			want:      http.StatusNotFound,
		},
		{
			name:      "scoped admin approves own major",
			actor:     func(f *handlerScopeFixture) *domain.User { return f.scopedAdmin },
			role:      string(domain.RoleTeacher),
			scope:     func(f *handlerScopeFixture) *uuid.UUID { return &f.rpl.ID },
			portfolio: func(f *handlerScopeFixture) *domain.Portfolio { return f.rplPending },
			want:      http.StatusOK,
		},
		{
			name:      "global admin approves any major",
			actor:     func(f *handlerScopeFixture) *domain.User { return f.globalAdmin },
			role:      string(domain.RoleAdmin),
			scope:     func(*handlerScopeFixture) *uuid.UUID { return nil },
			portfolio: func(f *handlerScopeFixture) *domain.Portfolio { return f.dkvPending },
			want:      http.StatusOK,
		},
		{
			name:      "unscoped moderator approves any major",
			actor:     func(f *handlerScopeFixture) *domain.User { return f.moderator },
			role:      string(domain.RoleTeacher),
			scope:     func(*handlerScopeFixture) *uuid.UUID { return nil },
			portfolio: func(f *handlerScopeFixture) *domain.Portfolio { return f.dkvPending },
			want:      http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := setupHandlerScopeTestDB(t)
			f := seedHandlerScopeFixture(t, db)
			adminHandler := NewAdminHandler(
				repository.NewAdminRepository(db),
				repository.NewUserRepository(db),
				repository.NewPortfolioRepository(db),
				nil,
			)
			actor := tc.actor(f)
			portfolio := tc.portfolio(f)
			app := newScopeTestApp(actor.ID, tc.role, tc.scope(f), nil, func(app *fiber.App) {
				app.Post("/admin/portfolios/:id/approve", adminHandler.ApprovePortfolio)
			})

			resp := doScopeRequest(t, app, http.MethodPost, "/admin/portfolios/"+portfolio.ID.String()+"/approve", `{}`)
			assert.Equal(t, tc.want, resp.StatusCode)

			var got domain.Portfolio
			require.NoError(t, db.First(&got, "id = ?", portfolio.ID).Error)
			if tc.want == http.StatusOK {
				assert.Equal(t, domain.StatusPublished, got.Status)
				var auditCount int64
				require.NoError(t, db.Model(&domain.AdminAuditLog{}).
					Where("action = ? AND target_id = ?", "portfolio.approve", portfolio.ID).
					Count(&auditCount).Error)
				assert.EqualValues(t, 1, auditCount)
			} else {
				assert.Equal(t, domain.StatusPendingReview, got.Status)
			}
		})
	}
}

func TestGetAssessmentAdminJurusanScope(t *testing.T) {
	db := setupHandlerScopeTestDB(t)
	f := seedHandlerScopeFixture(t, db)
	assessmentHandler := NewAssessmentHandler(
		repository.NewAssessmentRepository(db),
		repository.NewPortfolioRepository(db),
		repository.NewAdminRepository(db),
	)
	app := newScopeTestApp(f.scopedAdmin.ID, string(domain.RoleTeacher), &f.rpl.ID, []string{"assessments"}, func(app *fiber.App) {
		app.Get("/admin/assessments/:portfolio_id", assessmentHandler.GetAssessment)
	})

	resp := doScopeRequest(t, app, http.MethodGet, "/admin/assessments/"+f.dkvPublished.ID.String(), "")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	resp = doScopeRequest(t, app, http.MethodGet, "/admin/assessments/"+f.rplPublished.ID.String(), "")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUpdateContentBlockAdminJurusanScope(t *testing.T) {
	db := setupHandlerScopeTestDB(t)
	f := seedHandlerScopeFixture(t, db)
	contentBlockHandler := NewContentBlockHandler(repository.NewPortfolioRepository(db), repository.NewAdminRepository(db))
	app := newScopeTestApp(f.scopedAdmin.ID, string(domain.RoleTeacher), &f.rpl.ID, []string{"portfolios"}, func(app *fiber.App) {
		app.Patch("/portfolios/:portfolio_id/blocks/:block_id", contentBlockHandler.Update)
	})

	resp := doScopeRequest(t, app, http.MethodPatch,
		"/portfolios/"+f.dkvPublished.ID.String()+"/blocks/"+f.dkvBlock.ID.String(),
		`{"payload":{"content":"diubah"}}`)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var untouched domain.ContentBlock
	require.NoError(t, db.First(&untouched, "id = ?", f.dkvBlock.ID).Error)
	assert.Equal(t, "awal", untouched.Payload["content"])

	resp = doScopeRequest(t, app, http.MethodPatch,
		"/portfolios/"+f.rplPublished.ID.String()+"/blocks/"+f.rplBlock.ID.String(),
		`{"payload":{"content":"diubah"}}`)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var updated domain.ContentBlock
	require.NoError(t, db.First(&updated, "id = ?", f.rplBlock.ID).Error)
	assert.Equal(t, "diubah", updated.Payload["content"])

	var auditCount int64
	require.NoError(t, db.Model(&domain.AdminAuditLog{}).
		Where("action = ? AND target_id = ?", "portfolio.blocks.update", f.rplPublished.ID).
		Count(&auditCount).Error)
	assert.EqualValues(t, 1, auditCount)
}

func TestCreatePortfolioOwnerAdminJurusanScope(t *testing.T) {
	db := setupHandlerScopeTestDB(t)
	f := seedHandlerScopeFixture(t, db)
	portfolioHandler := NewPortfolioHandler(
		repository.NewPortfolioRepository(db),
		repository.NewUserRepository(db),
		nil, nil, nil,
		repository.NewAdminRepository(db),
	)
	app := newScopeTestApp(f.scopedAdmin.ID, string(domain.RoleTeacher), &f.rpl.ID, []string{"portfolios"}, func(app *fiber.App) {
		app.Post("/portfolios", portfolioHandler.Create)
	})

	resp := doScopeRequest(t, app, http.MethodPost, "/portfolios",
		`{"judul":"Karya Baru","user_id":"`+f.dkvStudent.ID.String()+`"}`)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&errBody))
	assert.Equal(t, "OWNER_OUT_OF_SCOPE", errBody.Error.Code)

	resp = doScopeRequest(t, app, http.MethodPost, "/portfolios",
		`{"judul":"Karya Baru","user_id":"`+f.rplStudent.ID.String()+`"}`)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var created domain.Portfolio
	require.NoError(t, db.Where("judul = ?", "Karya Baru").First(&created).Error)
	assert.Equal(t, f.rplStudent.ID, created.UserID)
	assert.Equal(t, domain.StatusPublished, created.Status)

	var auditCount int64
	require.NoError(t, db.Model(&domain.AdminAuditLog{}).
		Where("action = ? AND target_id = ?", "portfolio.create", created.ID).
		Count(&auditCount).Error)
	assert.EqualValues(t, 1, auditCount)
}

// A user whose Admin Jurusan scope is still set but who no longer holds the
// "portfolios" capability must not be able to create portfolios for others.
func TestCreatePortfolioScopeWithoutCapability(t *testing.T) {
	db := setupHandlerScopeTestDB(t)
	f := seedHandlerScopeFixture(t, db)
	portfolioHandler := NewPortfolioHandler(
		repository.NewPortfolioRepository(db),
		repository.NewUserRepository(db),
		nil, nil, nil,
		repository.NewAdminRepository(db),
	)
	app := newScopeTestApp(f.scopedAdmin.ID, string(domain.RoleTeacher), &f.rpl.ID, []string{}, func(app *fiber.App) {
		app.Post("/portfolios", portfolioHandler.Create)
	})

	resp := doScopeRequest(t, app, http.MethodPost, "/portfolios",
		`{"judul":"Karya Titipan","user_id":"`+f.rplStudent.ID.String()+`"}`)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var created domain.Portfolio
	require.NoError(t, db.Where("judul = ?", "Karya Titipan").First(&created).Error)
	assert.Equal(t, f.scopedAdmin.ID, created.UserID)
	assert.Equal(t, domain.StatusDraft, created.Status)
}
