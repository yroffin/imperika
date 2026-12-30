package settings

import (
	"maps"
	"strings"
	"testing"
)

var complete = map[string]string{"PLAYER_EMAILS": "p@example.com", "ADMIN_EMAILS": "A@Example.com",
	"OIDC_ISSUER": "https://team.example.com", "OIDC_CLIENT_ID": "id", "OIDC_CLIENT_SECRET": "CHANGE_ME_NOT"}

func load(changes map[string]string) (Settings, error) {
	env := maps.Clone(complete)
	maps.Copy(env, changes)
	return Load(func(name string) string { return env[name] })
}

func TestRoles(t *testing.T) {
	s, err := load(nil)
	if err != nil {
		t.Fatal(err)
	}
	for email, want := range map[string][2]bool{"p@example.com": {true, false}, "a@example.com": {true, true}, "x@example.com": {}, "": {}} {
		if got := [2]bool{s.Allows(email), s.IsAdmin(email)}; got != want {
			t.Errorf("%q: got %v, want %v", email, got, want)
		}
	}
}

func TestAWrongSettingIsNamed(t *testing.T) {
	for name, value := range map[string]string{"ADMIN_EMAILS": "CHANGE_ME", "PLAYER_EMAILS": "nobody", "OIDC_ISSUER": "http://team.example.com",
		"OIDC_CLIENT_ID": "", "OIDC_CLIENT_SECRET": "CHANGE_ME", "DEMO": "1"} {
		if _, err := load(map[string]string{name: value}); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s=%q: got %v", name, value, err)
		}
	}
}

func TestDemo(t *testing.T) {
	s, err := Load(func(name string) string { return map[string]string{"DEMO": "1"}[name] })
	if err != nil || !s.IsAdmin(DemoEmail) || s.Allows("x@example.com") {
		t.Errorf("got %+v, %v", s, err)
	}
}

// Unset, the files are those of the binary, and nothing is wrong.
func TestTheFilesOfTheGame(t *testing.T) {
	const file = "/etc/imperika/other.yaml"
	for variable, read := range map[string]func(Settings) string{
		"TECHNOLOGIES_FILE": func(s Settings) string { return s.TechnologiesFile },
		"SYSTEMS_FILE":      func(s Settings) string { return s.SystemsFile },
	} {
		for _, c := range []struct{ value, want string }{{"", ""}, {"CHANGE_ME", ""}, {file, file}} {
			for _, demo := range []string{"", "1"} {
				env := map[string]string{variable: c.value, "DEMO": demo}
				if demo == "1" {
					env["OIDC_CLIENT_ID"] = ""
				}
				if s, err := load(env); err != nil || read(s) != c.want || s.TechnologiesFile+s.SystemsFile != c.want {
					t.Errorf("%s: %q, demo %q: got %q, %v", variable, c.value, demo, read(s), err)
				}
			}
		}
	}
}
