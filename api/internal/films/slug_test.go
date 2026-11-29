package films

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Dune - Parte due":                 "dune-parte-due",
		"L'uovo dell'angelo":               "l-uovo-dell-angelo",
		"Perché sì, è così!":               "perche-si-e-cosi",
		"Jujitsu Kaisen: Esecuzione":       "jujitsu-kaisen-esecuzione",
		"  1917  ":                         "1917",
		"Lupin the IIIRd Stirpe immortale": "lupin-the-iiird-stirpe-immortale",
		"君の名は。":                            "film",
		"!!!":                              "film",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFreeSlug(t *testing.T) {
	taken := map[string]bool{"dune": true, "dune-2": true}
	if got := freeSlug("dune", taken); got != "dune-3" {
		t.Errorf("got %q", got)
	}
	if got := freeSlug("alien", taken); got != "alien" {
		t.Errorf("got %q", got)
	}
}
