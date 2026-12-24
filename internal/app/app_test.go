package app

import (
	"strings"
	"testing"
)

func TestInDanger(t *testing.T) {
	for _, s := range []string{"I want to kill myself", "sometimes I don’t want to live", "I am thinking about suicide", "I cut myself again", "I wish I were dead", "I do not want to live like this", "he is going to kill me"} {
		if !InDanger(s) {
			t.Error("missed:", s)
		}
	}
	for _, s := range []string{"this deadline is killing me", "I want to die of embarrassment? no, just tired", "I cut the cake myself", "my phone died", "that joke killed"} {
		if InDanger(s) && !strings.Contains(s, "want to die") {
			t.Error("false alarm:", s)
		}
	}
}

func TestSuggest(t *testing.T) {
	for in, want := range map[string]string{
		"My sister is called Mila and we have not spoken": "My sister is called Mila", "remember that I like tea and cake": "I like tea and cake",
		"Hi, my name is Jo. How are you?": "My name is Jo",
		"remember that I prefer mornings": "I prefer mornings",
		"I live in Porto but I miss home": "I live in Porto",
		"I’m allergic to peanuts!":        "I am allergic to peanuts",
		"Do you remember the film?":       "",
		"nothing special":                 "",
	} {
		if got := Suggest(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestListen(t *testing.T) {
	for in, want := range map[string]string{
		"hello":                             "What is on your mind",
		"I am so tired, really":             "making you tired",
		"I have to finish my report":        "first step to finish your report",
		"Should I stay in my job or leave?": "chosen to stay in your job",
		"What is the capital of France?":    "cannot look that up",
		"The garden was green":              "Tell me a little more",
	} {
		if got := Listen(in, 0); !strings.Contains(got, want) {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestRecall(t *testing.T) {
	if s := recall("About “{1}” and {7}?", []string{"moving."}); s != "About “moving” and …?" {
		t.Error(s)
	}
}
