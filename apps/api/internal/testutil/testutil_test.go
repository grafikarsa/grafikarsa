package testutil

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/password"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/store"
)

func TestNewDB(t *testing.T) {
	first, firstPool := NewDB(t)
	second, secondPool := NewDB(t)
	ctx := t.Context()

	var firstName, secondName string
	if err := firstPool.QueryRow(ctx, "SELECT current_database()").Scan(&firstName); err != nil {
		t.Fatalf("baca nama database pertama: %v", err)
	}
	if err := secondPool.QueryRow(ctx, "SELECT current_database()").Scan(&secondName); err != nil {
		t.Fatalf("baca nama database kedua: %v", err)
	}
	if firstName == secondName {
		t.Fatalf("dua NewDB memakai database yang sama: %s", firstName)
	}
	t.Logf("database pertama %s, database kedua %s", firstName, secondName)

	if _, err := firstPool.Exec(ctx, `INSERT INTO majors (code, name) VALUES ('rpl', 'Rekayasa Perangkat Lunak')`); err != nil {
		t.Fatalf("insert jurusan: %v", err)
	}

	majors, err := first.ListMajors(ctx)
	if err != nil {
		t.Fatalf("ListMajors database pertama: %v", err)
	}
	if len(majors) != 1 {
		t.Fatalf("database pertama punya %d jurusan, ingin 1", len(majors))
	}

	otherMajors, err := second.ListMajors(ctx)
	if err != nil {
		t.Fatalf("ListMajors database kedua: %v", err)
	}
	if len(otherMajors) != 0 {
		t.Fatalf("database kedua tidak terisolasi: %d jurusan", len(otherMajors))
	}

	for _, table := range []string{"works", "review_cases", "river_job"} {
		var exists bool
		err := firstPool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'public' AND table_name = $1
			)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("periksa tabel %s: %v", table, err)
		}
		if !exists {
			t.Fatalf("tabel %s tidak ada di database test", table)
		}
	}
}

func TestWithTxRollback(t *testing.T) {
	st, pool := NewDB(t)
	ctx := t.Context()
	wantErr := errors.New("batalkan transaksi")

	err := st.WithTx(ctx, func(q *store.Queries) error {
		if _, err := q.CreateBootstrapUser(ctx, bootstrapUser(t)); err != nil {
			return fmt.Errorf("insert dalam transaksi: %w", err)
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("WithTx mengembalikan %v, ingin %v", err, wantErr)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("hitung pengguna: %v", err)
	}
	if count != 0 {
		t.Fatalf("insert tidak dibatalkan: %d baris tersimpan", count)
	}
}

func TestWithTxCommit(t *testing.T) {
	st, pool := NewDB(t)
	ctx := t.Context()

	err := st.WithTx(ctx, func(q *store.Queries) error {
		_, err := q.CreateBootstrapUser(ctx, bootstrapUser(t))
		return err
	})
	if err != nil {
		t.Fatalf("WithTx: %v", err)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("hitung pengguna: %v", err)
	}
	if count != 1 {
		t.Fatalf("insert tidak tersimpan: %d baris", count)
	}
}

func TestNewS3(t *testing.T) {
	s3 := NewS3(t)
	if s3.Endpoint == "" || s3.AccessKey == "" || s3.SecretKey == "" || s3.Region == "" {
		t.Fatalf("pengaturan RustFS tidak lengkap: %+v", s3)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(s3.Endpoint + "/health")
	if err != nil {
		t.Fatalf("GET %s/health: %v", s3.Endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health mengembalikan %d, ingin 200", resp.StatusCode)
	}
}

func bootstrapUser(t *testing.T) store.CreateBootstrapUserParams {
	t.Helper()

	hash, err := password.Hash("rahasia-test")
	if err != nil {
		t.Fatalf("hash password test: %v", err)
	}

	return store.CreateBootstrapUserParams{
		AccountType:  "tendik",
		Username:     "guru.contoh",
		DisplayName:  "Guru Contoh",
		PasswordHash: hash,
	}
}
