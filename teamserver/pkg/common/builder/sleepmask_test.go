package builder

import "testing"

func TestParseSleepMaskTechnique(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"Foliage", sleepMaskFoliage},
		{"Ekko", sleepMaskEkko},
		{"Cronos", sleepMaskEkko},
		{"Zilean", sleepMaskZilean},
		{"WaitForSingleObjectEx", sleepMaskNone},
	}
	for _, c := range cases {
		got, err := ParseSleepMaskTechnique(c.in)
		if err != nil {
			t.Fatalf("%q: %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("%q = %d want %d", c.in, got, c.want)
		}
	}
}

func TestParseSleepMaskJmpGadget(t *testing.T) {
	if ParseSleepMaskJmpGadget("jmp rax") != SLEEPOBF_BYPASS_JMPRAX {
		t.Fatal("jmp rax")
	}
}