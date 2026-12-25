// Package app contains the product modules.
package app

import "github.com/imranbru99/pi-ai-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Candle", Tagline: "Someone to think out loud with",
	Description: "Candle is a self-hosted personal companion. Talk or type about your day, work through a decision with guided exercises, keep a mood log and choose exactly what it remembers. Conversations stay private to each person.",
	Repo:        "https://github.com/imranbru99/pi-ai-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "chat", Title: "Calm conversations", Text: "Short answers, one question at a time. Choose whether it should listen, think along, coach, explain or play a role."},
		{Icon: "brain", Title: "Memory you approve", Text: "Candle suggests what it could remember. Nothing is kept until you agree, and you can remove it at any time."},
		{Icon: "list", Title: "Guided exercises", Text: "Unload a busy head, make a decision or prepare a difficult talk, one question after another. They work without a language model."},
		{Icon: "chart", Title: "Days", Text: "Log how a day felt with one tap and a few words, and see the last weeks at a glance."},
		{Icon: "bell", Title: "Check-ins", Text: "Pick a time and a question. Candle opens the conversation for you."},
		{Icon: "shield", Title: "Private by design", Text: "Owners and managers cannot open other people's conversations, moods or memories. Export or delete everything yourself."},
	},
	FAQ: []platform.QA{
		{Q: "Do I need a language model?", A: "For open conversation, yes. Connect any endpoint that follows the OpenAI format, including models on your own computer. Without one, a simple built-in listener answers, and all exercises, moods, memories and check-ins work."},
		{Q: "Who can read my conversations?", A: "Only you, inside the app. Whoever runs the server can reach the database, and a connected model provider receives the messages you send."},
		{Q: "Is this therapy or medical advice?", A: "No. Candle is software for reflection. It is not a therapist and can be wrong. When a message suggests danger, it shows the helplines your workspace has chosen instead of a generated answer."},
		{Q: "Can I talk instead of typing?", A: "Yes, in Chrome, Edge and Safari. Some browsers send the sound to their maker's servers for recognition."},
		{Q: "Is Candle the same as Pi?", A: "No. It is an independent project with its own code and has no connection to Pi or Inflection AI."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Match", Blurb: "For yourself.", Limits: map[string]int64{"messages": 500, "seats": 2}, Perks: []string{"500 messages a month", "All exercises", "2 seats"}},
		{Key: "home", Name: "Lantern", Blurb: "For families and small groups.", Price: 1200, Limits: map[string]int64{"messages": 15000, "seats": 10}, Perks: []string{"15,000 messages a month", "Your own exercises", "10 seats"}},
		{Key: "org", Name: "Hearth", Blurb: "For schools, coaches and companies.", Price: 9900, Limits: map[string]int64{"messages": -1, "seats": -1}, Perks: []string{"Unlimited messages", "Your own helplines", "Unlimited seats"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/exercises", Label: "Exercises", Icon: "list", Min: "viewer"}, {Href: "/app/days", Label: "Days", Icon: "chart", Min: "viewer"}, {Href: "/app/memory", Label: "Memory", Icon: "brain", Min: "viewer"}, {Href: "/app/checkins", Label: "Check-ins", Icon: "bell", Min: "viewer"}, {Href: "/app/helplines", Label: "Helplines", Icon: "help", Min: "viewer"},
	},
	Metrics: map[string]string{"messages": "messages"},
	Post: platform.Post{Title: "A page for the end of the day", Summary: "Three questions that take five minutes.",
		Body: "A day often ends with the thing that went wrong, because that is the loudest. A few lines can put the rest next to it.\n\nAsk yourself what was heavy, what was light and what can wait until tomorrow. Answer in half sentences. You do not need to find a lesson.\n\nCandle has guided exercises that ask one question after another, and a page where you can note how a day felt. It is software and no replacement for a person. If things feel too heavy for too long, please talk to somebody you trust or to a doctor."},
	About:     []string{"A candle does not solve anything. It makes it easier to sit down and look.", "We think a companion should be honest about being software, keep quiet about what you tell it, and forget when you ask."},
	DocsIntro: "Talk to Candle from your own apps and manage shared exercises.",
}
