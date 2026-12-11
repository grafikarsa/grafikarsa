package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Admin Jurusan scope helpers.
//
// A scoped admin (users.admin_scope_jurusan_id IS NOT NULL) may only see and
// change data that belongs to one major (jurusan). Membership is derived from
// the user's CURRENT class: users.kelas_id -> kelas.jurusan_id. Users without a
// class (teachers, alumni without kelas) are outside every scope.
//
// Always apply scope in SQL (these helpers), never by filtering results in Go.

// ScopeUsersToJurusan restricts a query on the "users" table to users whose
// current class belongs to jurusanID.
func ScopeUsersToJurusan(jurusanID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(`EXISTS (
			SELECT 1 FROM kelas sk
			WHERE sk.id = users.kelas_id AND sk.jurusan_id = ? AND sk.deleted_at IS NULL
		)`, jurusanID)
	}
}

// ScopePortfoliosToJurusan restricts a query on the "portfolios" table to
// portfolios whose owner's current class belongs to jurusanID.
func ScopePortfoliosToJurusan(jurusanID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(`EXISTS (
			SELECT 1 FROM users su
			JOIN kelas sk ON sk.id = su.kelas_id AND sk.deleted_at IS NULL
			WHERE su.id = portfolios.user_id AND sk.jurusan_id = ?
		)`, jurusanID)
	}
}

// ScopeKelasToJurusan restricts a query on the "kelas" table to jurusanID.
func ScopeKelasToJurusan(jurusanID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("kelas.jurusan_id = ?", jurusanID)
	}
}

// UserInJurusan reports whether a non-deleted user's current class belongs to jurusanID.
func (r *AdminRepository) UserInJurusan(userID, jurusanID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.Table("users").
		Where("users.id = ? AND users.deleted_at IS NULL", userID).
		Scopes(ScopeUsersToJurusan(jurusanID)).
		Count(&n).Error
	return n > 0, err
}

// PortfolioInJurusan reports whether a non-deleted portfolio's owner belongs to jurusanID.
func (r *AdminRepository) PortfolioInJurusan(portfolioID, jurusanID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.Table("portfolios").
		Where("portfolios.id = ? AND portfolios.deleted_at IS NULL", portfolioID).
		Scopes(ScopePortfoliosToJurusan(jurusanID)).
		Count(&n).Error
	return n > 0, err
}

// KelasInJurusan reports whether a non-deleted class belongs to jurusanID.
func (r *AdminRepository) KelasInJurusan(kelasID, jurusanID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.Table("kelas").
		Where("kelas.id = ? AND kelas.deleted_at IS NULL", kelasID).
		Scopes(ScopeKelasToJurusan(jurusanID)).
		Count(&n).Error
	return n > 0, err
}
