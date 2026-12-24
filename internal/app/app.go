package app

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/imranbru99/pi-ai-alternative-source-code/internal/platform"
)

type (
	// Row is a database record.
	Row = platform.Row
	ctx = platform.Ctx
)

// Everything in these tables belongs to one person. Every query has to name the user.
const schema = `
CREATE TABLE IF NOT EXISTS chats(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, title TEXT NOT NULL, style TEXT NOT NULL DEFAULT 'listen', exercise TEXT NOT NULL DEFAULT '', questions TEXT NOT NULL DEFAULT '', closing TEXT NOT NULL DEFAULT '', step INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_chats ON chats(user_id,workspace_id,updated_at);
CREATE TABLE IF NOT EXISTS lines(id INTEGER PRIMARY KEY AUTOINCREMENT, chat_id INTEGER NOT NULL REFERENCES chats(id) ON DELETE CASCADE, role TEXT NOT NULL, kind TEXT NOT NULL DEFAULT '', text TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_lines ON lines(chat_id,id);
CREATE TABLE IF NOT EXISTS memories(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, text TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS moods(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, day TEXT NOT NULL, score INTEGER NOT NULL, note TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, UNIQUE(user_id,workspace_id,day));
CREATE TABLE IF NOT EXISTS checkins(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, at TEXT NOT NULL, days TEXT NOT NULL, question TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1, last_day TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL);
`

type service struct{ a *platform.App }

// Setup registers modules, pages and check-ins.
func Setup(bg context.Context, a *platform.App) error {
	s := &service{a}
	for _, m := range s.modules() {
		if err := a.AddResource(m); err != nil {
			return err
		}
	}
	if _, err := a.DB.Exec(schema); err != nil {
		return err
	}
	s.routes()
	a.Dashboard = s.talk
	a.Starter = s.starter
	a.Every(bg, 10*time.Second, func(context.Context) { s.remind(time.Now()) })
	return nil
}

func lines(s string) []string {
	out := []string{}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (s *service) modules() []*platform.Resource {
	return []*platform.Resource{
		{Key: "exercises", Title: "Exercises", Singular: "exercise", Order: "id", Desc: "Guided conversations, shared with everyone in the workspace. Answers stay private.", Show: s.showExercise, Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "about", Label: "What it is good for", Type: "text", List: true},
			{Name: "minutes", Label: "Minutes", Type: "number", Default: "5", List: true},
			{Name: "questions", Label: "Questions, one per line", Type: "textarea", Required: true, Help: "They are asked one after another. Write {1} to repeat the answer to the first question."},
			{Name: "closing", Label: "Last words", Type: "textarea", Help: "Shown after the last answer, above a summary."},
			{Name: "status", Label: "Status", Type: "select", Options: []string{"active", "draft"}, Default: "active", List: true},
		}, Check: func(_ *ctx, r Row) error {
			if n := len(lines(r.S("questions"))); n < 1 || n > 30 {
				return platform.UserError("Add between 1 and 30 questions.")
			}
			return nil
		}},
		{Key: "helplines", Title: "Helplines", Singular: "helpline", Write: "manager", Order: "id", Desc: "Shown when a message suggests danger. Check numbers and hours for your country regularly.", Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "region", Label: "Country or region", Type: "text", List: true},
			{Name: "contact", Label: "Phone or message", Type: "text", Required: true, List: true},
			{Name: "url", Label: "Website", Type: "url"},
			{Name: "hours", Label: "Hours", Type: "text", List: true},
		}},
	}
}

func (s *service) zone(uid int64) *time.Location {
	u, _ := s.a.DB.One("SELECT timezone FROM users WHERE id=?", uid)
	if l, err := time.LoadLocation(u.S("timezone")); err == nil {
		return l
	}
	return time.UTC
}

var starterExercises = [][4]string{
	{"Empty your head", "When everything is loud at once", "5", "What is taking up space in your head right now? Write everything, in any order.\nWhich one of these is really yours to carry today?\nWhat is the smallest thing you could do about it in ten minutes?\nWhat can wait until tomorrow without harm?"},
	{"Make a decision", "Two options and no peace", "8", "What do you have to decide?\nWhat are the options? Name at least two.\nImagine you chose the first one and a year has passed. What is good, and what do you miss?\nNow the same for the other option.\nWhat would you advise a close friend who has to decide “{1}”?\nWhat do you choose for now, and when will you look at it again?"},
	{"Prepare a hard talk", "Before you say it to them", "7", "Who do you need to talk to, and about what?\nWhat do you want to be different afterwards?\nHow might they see it?\nWrite your first sentence. Start with “I”, not with “you”.\nWhat will you do if it gets heated?"},
	{"End the day", "Three minutes before sleep", "3", "What went well today, even if it was small?\nWhat was heavy?\nWhat are you leaving here so that you do not take it to bed?"},
}

func (s *service) starter(ws, owner int64) error {
	base := func(r Row) Row {
		r["workspace_id"], r["created_by"], r["created_at"] = ws, owner, platform.Now()
		return r
	}
	for _, e := range starterExercises {
		if _, err := s.a.DB.Insert("exercises", base(Row{"name": e[0], "about": e[1], "minutes": e[2], "questions": e[3], "closing": "That was the last question. Here is what you wrote.", "status": "active"})); err != nil {
			return err
		}
	}
	for _, h := range [][5]string{{"Find a Helpline", "Worldwide directory", "findahelpline.com", "https://findahelpline.com", "See website"}, {"988 Suicide & Crisis Lifeline", "United States", "Call or text 988", "https://988lifeline.org", "All day, every day"}, {"Samaritans", "UK and Ireland", "116 123", "https://www.samaritans.org", "All day, every day"}} {
		if _, err := s.a.DB.Insert("helplines", base(Row{"name": h[0], "region": h[1], "contact": h[2], "url": h[3], "hours": h[4]})); err != nil {
			return err
		}
	}
	return nil
}

// remind opens a conversation for every check-in that is due.
func (s *service) remind(now time.Time) {
	rs, err := s.a.DB.All("SELECT c.* FROM checkins c JOIN members m ON m.user_id=c.user_id AND m.workspace_id=c.workspace_id JOIN users u ON u.id=c.user_id WHERE c.active=1 AND u.status='active'")
	if err != nil {
		slog.Error("check-ins", "err", err)
	}
	for _, r := range rs {
		t := now.In(s.zone(r.I("user_id")))
		weekend := t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
		if t.Format("15:04") != r.S("at") || (r.S("days") == "weekdays" && weekend) || (r.S("days") == "weekends" && !weekend) {
			continue
		}
		day := t.Format("2006-01-02")
		if n, err := s.a.DB.Changed("UPDATE checkins SET last_day=? WHERE id=? AND last_day<>?", day, r.I("id"), day); err != nil || n == 0 {
			continue
		}
		id, err := s.a.DB.Insert("chats", Row{"workspace_id": r.I("workspace_id"), "user_id": r.I("user_id"), "title": "Check-in, " + t.Format("2 January"), "created_at": platform.Now(), "updated_at": platform.Now()})
		if err == nil {
			err = s.write(id, "candle", "", r.S("question"))
		}
		if err != nil {
			slog.Error("check-in", "err", err)
			continue
		}
		s.a.Notify(r.I("user_id"), r.S("question"), fmt.Sprintf("/app?chat=%d", id))
	}
}

func (s *service) write(chat int64, role, kind, text string) error {
	_, err := s.a.DB.Insert("lines", Row{"chat_id": chat, "role": role, "kind": kind, "text": text, "created_at": platform.Now()})
	return err
}

// Seed adds sample records for the demo.
func Seed(a *platform.App, ws, owner int64) error {
	s, now := &service{a}, platform.Now()
	if err := s.starter(ws, owner); err != nil {
		return err
	}
	chat := func(title string, ago int64, exercise string, ls ...string) error {
		id, err := a.DB.Insert("chats", Row{"workspace_id": ws, "user_id": owner, "title": title, "exercise": exercise, "created_at": now - ago, "updated_at": now - ago})
		if err == nil && exercise != "" {
			err = s.write(id, "candle", "exercise", lines(starterExercises[1][3])[0])
		}
		for i, l := range ls {
			if err == nil {
				err = s.write(id, []string{"you", "candle"}[i%2], "", l)
			}
		}
		return err
	}
	if err := chat("Tired after the workshop", 4*86400, "", "I am tired after two days of workshop", Listen("I am tired after two days of workshop", 0), "Too many people talking at the same time, I think", "What would you say to a friend who told you this?"); err != nil {
		return err
	}
	if err := chat("The Lisbon question", 86400, "Make a decision", "Whether to take the job in Lisbon", "What are the options? Name at least two.", "Take it in March, or stay and ask for a different role here", "Imagine you chose the first one and a year has passed. What is good, and what do you miss?"); err != nil {
		return err
	}
	if _, err := a.DB.Run("UPDATE chats SET questions=?,step=3 WHERE exercise<>'' AND user_id=?", starterExercises[1][3], owner); err != nil {
		return err
	}
	if err := chat("Talk with Mila on Friday", 60, "", "My sister is called Mila and we have not spoken since the summer", "What would you like your sister to understand?", "That I was not angry about the house. I was sad that nobody asked me.", "That is a clear sentence. Could you say it to her exactly like that?", "Maybe. I have to call her on Friday anyway", "What would be the smallest first step to call her on Friday anyway?"); err != nil {
		return err
	}
	for _, m := range []string{"My sister is called Mila", "I work as a landscape architect", "I think better when I walk"} {
		if _, err := a.DB.Insert("memories", Row{"workspace_id": ws, "user_id": owner, "text": m, "created_at": now}); err != nil {
			return err
		}
	}
	notes := map[int]string{0: "Said it out loud for the first time.", 2: "Two days of workshop, no quiet corner.", 5: "Walked home along the river."}
	for i, v := range []int{4, 3, 2, 3, 4, 5, 4, 3, 3, 2, 1, 2, 3, 4, 4, 3, 5, 4, 3, 2} {
		if _, err := a.DB.Insert("moods", Row{"workspace_id": ws, "user_id": owner, "day": time.Now().UTC().AddDate(0, 0, -i).Format("2006-01-02"), "score": v, "note": notes[i], "created_at": now}); err != nil {
			return err
		}
	}
	_, err := a.DB.Insert("checkins", Row{"workspace_id": ws, "user_id": owner, "at": "20:30", "days": "every_day", "question": "What stayed with you from today?", "created_at": now})
	return err
}
