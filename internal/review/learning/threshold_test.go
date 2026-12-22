package learning

import "testing"

func TestRuleRefusal(t *testing.T) {
	const reply = "Это не баг:\nретраи   делает API-шлюз."
	for _, c := range []struct {
		name, basis, quote string
		ok                 bool
	}{
		{"external fact", BasisExternalFact, "ретраи делает API-шлюз", true},
		{"convention", BasisConvention, "Ретраи делает api-шлюз", true},
		{"line break and guillemets", BasisExternalFact, "«это не баг: ретраи делает API-шлюз»", true},
		{"inner markup and dash", BasisExternalFact, "`ретраи` делает **API — шлюз**", true},
		{"part of a word", BasisConvention, "то не баг", false},
		{"repo fact", BasisRepoFact, "ретраи делает API-шлюз", false},
		{"this case", BasisThisCase, "ретраи делает API-шлюз", false},
		{"no basis", "", "ретраи делает API-шлюз", false},
		{"unknown basis", "other", "ретраи делает API-шлюз", false},
		{"quote from elsewhere", BasisConvention, "нет ретраев при вызове", false},
		{"empty quote", BasisConvention, "  ", false},
		{"one word", BasisConvention, "ретраи", false},
	} {
		if got := ruleRefusal(c.basis, c.quote, reply); (got == "") != c.ok {
			t.Errorf("%s: refusal %q", c.name, got)
		}
	}
}

func TestExtractOutputRefusal(t *testing.T) {
	ok := ExtractOutput{Basis: BasisExternalFact, Quote: "делает API-шлюз"}
	if why := ok.refusal("ретраи делает API-шлюз"); why != "" {
		t.Fatalf("refused: %q", why)
	}
	ok.OptOut = true
	if ok.refusal("ретраи делает API-шлюз") == "" {
		t.Fatal("an opted-out reply must be refused")
	}
}

// The model rarely copies punctuation faithfully: only the words are compared.
func TestRuleRefusalComparesWords(t *testing.T) {
	const reply = "> так принято:\n- в отчётах \"godoc\" не пишем"
	if why := ruleRefusal(BasisConvention, "так принято: в отчетах «godoc» не пишем", reply); why != "" {
		t.Fatalf("refused: %q", why)
	}
}
