package config

import "testing"

func TestShouldGenerate_AllFalse(t *testing.T) {
	cfg := Generate{}
	for _, f := range []string{"types.gen.go", "types.gen_test.go", "client.gen.go", "client.gen_test.go"} {
		if !cfg.ShouldGenerate(f) {
			t.Errorf("ShouldGenerate(%q) = false, want true", f)
		}
	}

	for _, f := range []string{"server.gen.go", "other.go"} {
		if cfg.ShouldGenerate(f) {
			t.Errorf("ShouldGenerate(%q) = true, want false", f)
		}
	}
}

func TestShouldGenerate_Selective(t *testing.T) {
	cfg := Generate{Types: true, Server: true}
	want := map[string]bool{
		"types.gen.go":       true,
		"types.gen_test.go":  true, // the types' tests go with the types
		"client.gen.go":      false,
		"client.gen_test.go": false,
		"server.gen.go":      true,
		"other.go":           false,
	}
	for f, w := range want {
		if got := cfg.ShouldGenerate(f); got != w {
			t.Errorf("ShouldGenerate(%q) = %v, want %v", f, got, w)
		}
	}
}

func TestShouldGenerate_TypesTestFollowsTypes(t *testing.T) {
	if (Generate{Client: true, ClientTest: true}).ShouldGenerate("types.gen_test.go") {
		t.Error("without the types: want no tests of them")
	}
}

func TestShouldGenerate_Fake(t *testing.T) {
	cfg := Generate{Client: true, Fake: true}
	for _, f := range []string{"server.gen.go", "fake.gen.go", FakeClient} {
		if !cfg.ShouldGenerate(f) {
			t.Errorf("ShouldGenerate(%q) = false, want true: a fake needs it", f)
		}
	}

	if (Generate{Client: true}).ShouldGenerate("fake.gen.go") {
		t.Error("ShouldGenerate(fake.gen.go) = true without Fake")
	}
}
