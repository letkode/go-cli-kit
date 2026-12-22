package buildinfo

import "testing"

func TestEnvPrefix(t *testing.T) {
	for in, want := range map[string]string{"bwkeyssh": "BWKEYSSH_", "db-anon": "DB_ANON_", "my.tool 2": "MY_TOOL_2_"} {
		if got := EnvPrefix(in); got != want {
			t.Errorf("EnvPrefix(%q) = %q, want %q", in, got, want)
		}
	}
}
