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

type adminScopeHandlerFixture struct {
	db                 *gorm.DB
	repo               *repository.AdminRepository
	userRepo           *repository.UserRepository
	h                  *AdminHandler
	rpl, dkv           *domain.Jurusan
	kelasRPL, kelasDKV *domain.Kelas
	siswaRPL, siswaDKV *domain.User
	guruRPL            *domain.User
}

func setupAdminScopeHandlerTest(t *testing.T) *adminScopeHandlerFixture {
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
		&domain.UserSocialLink{},
		&domain.StudentClassHistory{},
		&domain.Portfolio{},
		&domain.AdminAuditLog{},
	))

	f := &adminScopeHandlerFixture{db: db}
	f.repo = repository.NewAdminRepository(db)
	f.userRepo = repository.NewUserRepository(db)
	f.h = NewAdminHandler(f.repo, f.userRepo, repository.NewPortfolioRepository(db), nil)

	f.rpl = &domain.Jurusan{BaseModel: domain.BaseModel{ID: uuid.New()}, Nama: "Rekayasa Perangkat Lunak", Kode: "RPL"}
	f.dkv = &domain.Jurusan{BaseModel: domain.BaseModel{ID: uuid.New()}, Nama: "Desain Komunikasi Visual", Kode: "DKV"}
	require.NoError(t, db.Create(f.rpl).Error)
	require.NoError(t, db.Create(f.dkv).Error)

	ta := &domain.TahunAjaran{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunMulai: 2026, IsActive: true}
	require.NoError(t, db.Create(ta).Error)

	f.kelasRPL = &domain.Kelas{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunAjaranID: ta.ID, JurusanID: f.rpl.ID, Tingkat: 10, Rombel: "A", Nama: "X-RPL-A"}
	f.kelasDKV = &domain.Kelas{BaseModel: domain.BaseModel{ID: uuid.New()}, TahunAjaranID: ta.ID, JurusanID: f.dkv.ID, Tingkat: 10, Rombel: "A", Nama: "X-DKV-A"}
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

	return f
}

// appFor builds a Fiber app that stubs the auth/capability middleware. A nil
// scope simulates a global admin, a non-nil scope an Admin Jurusan.
func (f *adminScopeHandlerFixture) appFor(scope *uuid.UUID) *fiber.App {
	adminID := uuid.New()
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("userID", adminID)
		c.Locals("userRole", "teacher")
		if scope != nil {
			c.Locals("adminScopeJurusanID", scope)
		}
		return c.Next()
	})
	app.Get("/users/:id", f.h.GetUser)
	app.Post("/users", f.h.CreateUser)
	app.Patch("/users/:id", f.h.UpdateUser)
	app.Patch("/users/:id/password", f.h.ResetUserPassword)
	app.Delete("/users/:id", f.h.DeleteUser)
	app.Post("/users/:id/activate", f.h.ActivateUser)
	app.Post("/users/:id/deactivate", f.h.DeactivateUser)
	app.Get("/kelas", f.h.ListKelas)
	app.Delete("/kelas/:id", f.h.DeleteKelas)
	app.Get("/kelas/:id/students", f.h.GetKelasStudents)
	return app
}

func jsonRequest(t *testing.T, method, target, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func assertErrorCode(t *testing.T, resp *http.Response, status int, code string) {
	t.Helper()
	assert.Equal(t, status, resp.StatusCode)
	var body struct {
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.NotNil(t, body.Error)
	assert.Equal(t, code, body.Error.Code)
}

func TestScopedAdminGetUser(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(&f.rpl.ID)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/users/"+f.siswaDKV.ID.String(), nil))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusNotFound, "NOT_FOUND")

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/users/"+f.siswaRPL.ID.String(), nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Teachers are outside a scoped admin's view even when they sit in a class.
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/users/"+f.guruRPL.ID.String(), nil))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusNotFound, "NOT_FOUND")
}

func TestGlobalAdminGetUser(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(nil)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/users/"+f.siswaDKV.ID.String(), nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestScopedAdminCreateUser(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(&f.rpl.ID)

	teacherBody, _ := json.Marshal(map[string]interface{}{
		"username": "new_teacher",
		"email":    "new_teacher@example.test",
		"password": "password123",
		"nama":     "Guru Baru",
		"role":     "teacher",
		"kelas_id": f.kelasRPL.ID,
	})
	resp, err := app.Test(jsonRequest(t, http.MethodPost, "/users", string(teacherBody)))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusUnprocessableEntity, "ROLE_NOT_ALLOWED")

	outOfScopeBody, _ := json.Marshal(map[string]interface{}{
		"username": "new_student",
		"email":    "new_student@example.test",
		"password": "password123",
		"nama":     "Siswa Baru",
		"role":     "student",
		"kelas_id": f.kelasDKV.ID,
	})
	resp, err = app.Test(jsonRequest(t, http.MethodPost, "/users", string(outOfScopeBody)))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusUnprocessableEntity, "KELAS_OUT_OF_SCOPE")

	inScopeBody, _ := json.Marshal(map[string]interface{}{
		"username": "new_student_rpl",
		"email":    "new_student_rpl@example.test",
		"password": "password123",
		"nama":     "Siswa RPL Baru",
		"role":     "student",
		"kelas_id": f.kelasRPL.ID,
	})
	resp, err = app.Test(jsonRequest(t, http.MethodPost, "/users", string(inScopeBody)))
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestScopedAdminUpdateUser(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(&f.rpl.ID)

	body, _ := json.Marshal(map[string]interface{}{"kelas_id": f.kelasDKV.ID})
	resp, err := app.Test(jsonRequest(t, http.MethodPatch, "/users/"+f.siswaRPL.ID.String(), string(body)))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusUnprocessableEntity, "KELAS_OUT_OF_SCOPE")

	roleBody, _ := json.Marshal(map[string]interface{}{"role": "teacher"})
	resp, err = app.Test(jsonRequest(t, http.MethodPatch, "/users/"+f.siswaRPL.ID.String(), string(roleBody)))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusUnprocessableEntity, "ROLE_NOT_ALLOWED")

	moveBody, _ := json.Marshal(map[string]interface{}{"kelas_id": f.kelasRPL.ID, "nama": "Siswa RPL Diperbarui"})
	resp, err = app.Test(jsonRequest(t, http.MethodPatch, "/users/"+f.siswaRPL.ID.String(), string(moveBody)))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestScopedAdminDeleteKelas(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(&f.rpl.ID)

	resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/kelas/"+f.kelasDKV.ID.String(), nil))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusNotFound, "NOT_FOUND")

	resp, err = app.Test(httptest.NewRequest(http.MethodDelete, "/kelas/"+f.kelasRPL.ID.String(), nil))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusConflict, "KELAS_IN_USE")
}

func TestScopedAdminListKelas(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(&f.rpl.ID)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/kelas?jurusan_id="+f.dkv.ID.String(), nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Data []struct {
			ID uuid.UUID `json:"id"`
		} `json:"data"`
		Meta struct {
			TotalCount int64 `json:"total_count"`
		} `json:"meta"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Empty(t, body.Data)
	assert.EqualValues(t, 0, body.Meta.TotalCount)
}

func TestScopedAdminDeleteUserOutsideScope(t *testing.T) {
	f := setupAdminScopeHandlerTest(t)
	app := f.appFor(&f.rpl.ID)

	resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/users/"+f.siswaDKV.ID.String(), nil))
	require.NoError(t, err)
	assertErrorCode(t, resp, http.StatusNotFound, "NOT_FOUND")

	var count int64
	require.NoError(t, f.db.Model(&domain.User{}).Where("id = ?", f.siswaDKV.ID).Count(&count).Error)
	assert.EqualValues(t, 1, count)
}
