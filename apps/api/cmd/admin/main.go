// Command admin manages Grafikarsa administrator accounts.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/config"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/db"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/password"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/store"
)

const usage = `Pakai: admin <perintah>

Perintah:
  create   Buat akun admin pertama dan tampilkan password sementara

Opsi create:
  --name <nama>            Wajib. Nama tampilan admin.
  --username <username>    Wajib. Huruf kecil, angka, titik, atau garis bawah (3-30 karakter).
  --account-type <jenis>   tendik (default) atau guru.`

const temporaryPasswordLength = 16

var usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,30}$`)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		//nolint:staticcheck // usage text is a multi-line help block, not an error message
		return errors.New(usage)
	}

	switch args[0] {
	case "create":
		return create(ctx, args[1:])
	default:
		return fmt.Errorf("perintah %q tidak dikenal\n\n%s", args[0], usage)
	}
}

func create(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("create", flag.ExitOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, usage)
	}

	name := fs.String("name", "", "nama tampilan admin")
	username := fs.String("username", "", "username admin")
	accountType := fs.String("account-type", "tendik", "jenis akun: tendik atau guru")
	_ = fs.Parse(args)

	if fs.NArg() != 0 {
		//nolint:staticcheck // usage text is a multi-line help block, not an error message
		return errors.New(usage)
	}
	displayName := strings.TrimSpace(*name)
	if displayName == "" {
		return errors.New("--name wajib diisi")
	}
	if *username == "" {
		return errors.New("--username wajib diisi")
	}
	if !usernamePattern.MatchString(*username) {
		return fmt.Errorf("username %q tidak valid: gunakan huruf kecil, angka, titik, atau garis bawah (3-30 karakter)", *username)
	}
	if *accountType != "tendik" && *accountType != "guru" {
		return fmt.Errorf("--account-type %q tidak valid: pilih tendik atau guru", *accountType)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("muat konfigurasi: %w", err)
	}

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("buka database: %w", err)
	}
	defer pool.Close()

	temporaryPassword, err := password.Generate(temporaryPasswordLength)
	if err != nil {
		return fmt.Errorf("buat password sementara: %w", err)
	}
	hash, err := password.Hash(temporaryPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	st := store.NewStore(pool)
	err = st.WithTx(ctx, func(q *store.Queries) error {
		userID, err := q.CreateBootstrapUser(ctx, store.CreateBootstrapUserParams{
			AccountType:  *accountType,
			Username:     *username,
			DisplayName:  displayName,
			PasswordHash: hash,
		})
		if err != nil {
			return err
		}

		return q.GrantRole(ctx, store.GrantRoleParams{
			UserID:    userID,
			Role:      "admin",
			MajorID:   uuid.NullUUID{},
			GrantedBy: uuid.NullUUID{},
		})
	})
	if err != nil {
		if isUsernameTaken(err) {
			return errors.New("username sudah dipakai")
		}
		return fmt.Errorf("buat admin: %w", err)
	}

	fmt.Printf("Admin dibuat. Username: %s\n", *username)
	fmt.Printf("Password sementara: %s\n", temporaryPassword)
	fmt.Println("Simpan sekarang; password ini tidak ditampilkan lagi. Wajib diganti saat masuk pertama.")
	return nil
}

// isUsernameTaken reports whether err is the unique violation on
// users_username_key.
func isUsernameTaken(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_username_key"
}
