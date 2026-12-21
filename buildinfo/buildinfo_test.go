package buildinfo

import "testing"

func TestEnvPrefix(t *testing.T) {
	for in, want := range map[string]string{"bwkeyssh": "BWKEYSSH_", "db-anon": "DB_ANON_"} {
		if got := EnvPrefix(in); got != want {
			t.Errorf("EnvPrefix(%q) = %q, want %q", in, got, want)
		}
	}
}
