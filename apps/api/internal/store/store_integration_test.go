package store_test

import (
	"testing"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/testutil"
)

func TestListMajors(t *testing.T) {
	st, pool := testutil.NewDB(t)
	ctx := t.Context()

	_, err := pool.Exec(ctx, `
		INSERT INTO majors (code, name) VALUES
			('rpl', 'Rekayasa Perangkat Lunak'),
			('dkv', 'Desain Komunikasi Visual')`)
	if err != nil {
		t.Fatalf("insert jurusan: %v", err)
	}

	majors, err := st.ListMajors(ctx)
	if err != nil {
		t.Fatalf("ListMajors: %v", err)
	}

	want := []string{"Desain Komunikasi Visual", "Rekayasa Perangkat Lunak"}
	if len(majors) != len(want) {
		t.Fatalf("ListMajors mengembalikan %d jurusan, ingin %d", len(majors), len(want))
	}
	for i, name := range want {
		if majors[i].Name != name {
			t.Fatalf("jurusan ke-%d = %q, ingin %q", i, majors[i].Name, name)
		}
	}
}
