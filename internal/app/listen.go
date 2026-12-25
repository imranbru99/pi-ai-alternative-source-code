package app

import (
	"regexp"
	"strings"
)

// Phrases that clearly speak about suicide, self-harm or acute danger. English only; the model prompt covers the rest.
var danger = regexp.MustCompile(`(?i)\b(kill(ing)? myself|suicid(e|al)|end(ing)? (my life|it all)|take my (own )?life|want to die|wish i (was|were) dead|better off dead|(don'?t|do not) want to (live|be alive|wake up)|no reason to live|(hurt|harm|cut)(ting|ing)? myself|self[- ]?harm|over-?dos(e|ed|ing)|(he|she|they|someone) (is|are) going to kill me)\b`)

// InDanger reports whether a message needs the care answer.
func InDanger(s string) bool { return danger.MatchString(strings.ReplaceAll(s, "’", "'")) }

const care = "I am glad you wrote that down. This is more than software should handle, and you deserve a person right now. If you are in danger, call your local emergency number. The people below can talk with you.\n\nCan you reach one of them, or someone you trust, in the next few minutes? I will still be here afterwards."

var fact = []struct {
	re  *regexp.Regexp
	out string
}{
	{regexp.MustCompile(`(?i)\bplease remember (?:that )?(.{3,200})`), "$1"},
	{regexp.MustCompile(`(?i)^remember (?:that )?(.{3,200})`), "$1"},
	{regexp.MustCompile(`(?i)\bmy name is ([\p{L}' -]{2,40})`), "My name is $1"},
	{regexp.MustCompile(`(?i)\bi (?:work|have a job) as an? ([\p{L}\d' -]{3,60})`), "I work as a $1"},
	{regexp.MustCompile(`(?i)\bi live in ([\p{L}' -]{2,60})`), "I live in $1"},
	{regexp.MustCompile(`(?i)\bmy (mother|father|mum|mom|dad|sister|brother|wife|husband|partner|son|daughter|friend|dog|cat|boss) is (?:called|named) ([\p{L}' -]{2,40})`), "My $1 is called $2"},
	{regexp.MustCompile(`(?i)\bmy birthday is (?:on )?([\p{L}\d ]{3,30})`), "My birthday is $1"},
	{regexp.MustCompile(`(?i)\bi(?:'m| am) allergic to ([\p{L}' -]{3,60})`), "I am allergic to $1"},
	{regexp.MustCompile(`(?i)\bi(?:'m| am) (?:learning|training for) ([\p{L}\d' -]{3,60})`), "I am working on $1"},
}

// Suggest finds something worth remembering, or "".
func Suggest(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "’", "'"))
	for n, f := range fact {
		m := f.re.FindStringSubmatchIndex(s)
		if m == nil {
			continue
		}
		out := string(f.re.ExpandString(nil, f.out, s, m))
		if i := strings.IndexAny(out, ".!?\n;"); i > 0 {
			out = out[:i]
		}
		for _, w := range []string{" but ", " because ", " so i ", " and "} {
			if n < 2 && w == " and " {
				continue // the words after “remember” are kept as they are
			}
			if i := foldIndex(out, w); i > 0 {
				out = out[:i]
			}
		}
		if out = strings.TrimSpace(out); len(out) > 2 {
			r := []rune(out)
			return strings.ToUpper(string(r[:1])) + string(r[1:])
		}
	}
	return ""
}

var turn = map[string]string{"i": "you", "i'm": "you are", "i've": "you have", "i'll": "you will", "i'd": "you would", "me": "you", "my": "your", "mine": "yours", "myself": "yourself", "am": "are", "you": "I", "your": "my"}

func mirror(s string) string {
	ws := strings.Fields(strings.ToLower(strings.Trim(s, " .!?")))
	for i, w := range ws {
		if t, ok := turn[strings.Trim(w, ",")]; ok {
			ws[i] = t
		}
	}
	return strings.Join(ws, " ")
}

var rules = []struct {
	re  *regexp.Regexp
	out []string
}{
	{regexp.MustCompile(`(?i)^(hi|hello|hey|good (morning|evening|afternoon))\b.{0,20}$`), []string{"Hello. What is on your mind today?", "Good to see you. How has the day been so far?"}},
	{regexp.MustCompile(`(?i)\b(thanks|thank you)\b`), []string{"You are welcome. Is there anything you want to take with you from this?"}},
	{regexp.MustCompile(`(?i)^(bye|goodbye|good night|see you)\b`), []string{"Take care. This conversation stays here for when you want to go on."}},
	{regexp.MustCompile(`(?i)\bshould i (.+?) or (.+)`), []string{"Suppose you had already chosen to %1. What would you miss about the other option? The exercise “Make a decision” takes you through this step by step."}},
	{regexp.MustCompile(`(?i)\bi(?:'m| am) (?:so |really |very |a bit |feeling )*(sad|angry|tired|anxious|worried|stressed|lonely|nervous|afraid|scared|overwhelmed|exhausted|frustrated|upset|bored|happy|proud|excited|relieved|grateful)\b`), []string{"What is making you %1 at the moment?", "When did you first notice feeling %1?"}},
	{regexp.MustCompile(`(?i)\bi feel (?:like )?(.{3,80})`), []string{"You feel %1. What happened just before that?", "How long have you felt that way?"}},
	{regexp.MustCompile(`(?i)\bi (?:need|have) to (.{3,80})`), []string{"What would be the smallest first step to %1?", "What makes it hard to %1?"}},
	{regexp.MustCompile(`(?i)\bi want (?:to )?(.{3,80})`), []string{"What would be different if you got that?"}},
	{regexp.MustCompile(`(?i)\bi can(?:'t|not) (.{3,80})`), []string{"What have you already tried so that you can %1?", "What would help you to %1?"}},
	{regexp.MustCompile(`(?i)\bbecause (.{3,100})`), []string{"Is that the whole reason, or is there something behind it?"}},
	{regexp.MustCompile(`(?i)\bmy (boss|mother|father|mum|mom|dad|sister|brother|wife|husband|partner|son|daughter|friend|colleague|team)\b`), []string{"What would you like your %1 to understand?", "What do you think your %1 sees in this?"}},
	{regexp.MustCompile(`\?\s*$`), []string{"I am the simple built-in listener, so I cannot look that up. What do you already know about it?"}},
}

var open = []string{"Tell me a little more about that.", "What part of this matters most to you?", "What would you say to a friend who told you this?", "And what would you like to happen next?", "What is the hardest bit?"}

// Listen is the built-in answer when no model is connected.
func Listen(said string, n int) string {
	s := strings.TrimSpace(strings.ReplaceAll(said, "’", "'"))
	for _, r := range rules {
		m := r.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		out := r.out[n%len(r.out)]
		if len(m) > 1 && strings.Contains(out, "%1") {
			x := m[1]
			if i := strings.IndexAny(x, ".,!?;"); i > 0 {
				x = x[:i]
			}
			out = strings.ReplaceAll(out, "%1", mirror(x))
		}
		return out
	}
	return open[n%len(open)]
}

// foldIndex finds sub in s without regard to case and returns a position in s itself.
// Lower-casing s first would move positions, because some letters change their length.
func foldIndex(s, sub string) int {
	for i := range s {
		if len(s)-i < len(sub) {
			break
		}
		if strings.EqualFold(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}
