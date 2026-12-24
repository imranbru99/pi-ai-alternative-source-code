package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/imranbru99/pi-ai-alternative-source-code/internal/agent"
	"github.com/imranbru99/pi-ai-alternative-source-code/internal/platform"
)

var styles = []Row{
	{"key": "listen", "name": "Listen", "prompt": "Mostly listen. Reflect what you heard in one sentence and ask one open question. Do not give advice unless asked."},
	{"key": "think", "name": "Think along", "prompt": "Think along. Offer one fresh angle or a gentle counter-argument, then ask one question."},
	{"key": "coach", "name": "Coach", "prompt": "Coach towards action. Help to find one small, concrete next step and a time for it."},
	{"key": "explain", "name": "Explain", "prompt": "Explain clearly for a curious beginner, with one everyday example. Say so when you are not sure."},
	{"key": "practise", "name": "Practise", "prompt": "Play the other person in a conversation the user wants to practise. If you do not know who to play, ask. Stay in the role, and give short feedback when the user says stop."},
}

func style(key string) Row {
	for _, s := range styles {
		if s.S("key") == key {
			return s
		}
	}
	return styles[0]
}

var scores = []string{"", "Rough", "Low", "Okay", "Good", "Bright"}

func (s *service) model(ws Row) agent.Model {
	t := .8
	if ws.S("llm_base") != "" && ws.S("llm_model") != "" {
		return agent.Model{Base: ws.S("llm_base"), Name: ws.S("llm_model"), Key: s.a.Open(ws.S("llm_key")), AllowPrivate: s.a.Cfg.AllowPrivateNet, Temperature: &t, MaxTokens: 700}
	}
	return agent.Model{Base: s.a.Cfg.LLMBase, Name: s.a.Cfg.LLMModel, Key: s.a.Cfg.LLMKey, AllowPrivate: true, Temperature: &t, MaxTokens: 700}
}

// chat returns a conversation of the signed-in person only.
func (s *service) chat(c *ctx, id int64) (Row, error) {
	r, err := s.a.DB.One("SELECT * FROM chats WHERE id=? AND user_id=? AND workspace_id=?", id, c.UID(), c.WSID())
	if err == nil && r == nil {
		err = platform.ErrNotFound
	}
	return r, err
}

func (s *service) newChat(c *ctx, title, styleKey string) (Row, error) {
	id, err := s.a.DB.Insert("chats", Row{"workspace_id": c.WSID(), "user_id": c.UID(), "title": platform.Trunc(60, title), "style": style(styleKey).S("key"), "created_at": platform.Now(), "updated_at": platform.Now()})
	if err != nil {
		return nil, err
	}
	return s.chat(c, id)
}

func (s *service) prompt(c *ctx, ch Row) []agent.Message {
	var b strings.Builder
	b.WriteString("You are Candle, a calm companion for thinking out loud. You are software and say so when asked. Speak plainly and warmly in two to four short sentences, without lists, headings or flattery. Ask at most one question. Answer in the language of the user. Never claim feelings, a body or a past. You are not a therapist or doctor: do not diagnose, and suggest a professional when it fits. If the user may be in danger or may harm someone, say that clearly, encourage them to contact local emergency services or a helpline now, and do not continue with other topics.\n")
	b.WriteString(style(ch.S("style")).S("prompt"))
	b.WriteString("\nIt is " + time.Now().In(s.zone(c.UID())).Format("Monday, 2 January 2006 15:04") + " for the user, whose name is " + c.User.S("name") + ".")
	ms, _ := s.a.DB.All("SELECT text FROM memories WHERE user_id=? AND workspace_id=? ORDER BY id DESC LIMIT 60", c.UID(), c.WSID())
	if len(ms) > 0 {
		b.WriteString("\nThe user asked you to remember these notes. Use them only when they matter:")
		for _, m := range ms {
			b.WriteString("\n- " + m.S("text"))
		}
	}
	out := []agent.Message{{Role: "system", Content: b.String()}}
	ls, _ := s.a.DB.All("SELECT * FROM (SELECT * FROM lines WHERE chat_id=? ORDER BY id DESC LIMIT 40) ORDER BY id", ch.I("id"))
	size := 0
	for _, l := range ls {
		size += len(l.S("text"))
	}
	for _, l := range ls {
		if size > 24000 {
			size -= len(l.S("text"))
			continue
		}
		role := "assistant"
		if l.S("role") == "you" {
			role = "user"
		}
		out = append(out, agent.Message{Role: role, Content: l.S("text")})
	}
	return out
}

var back = regexp.MustCompile(`\{(\d{1,2})\}`)

// recall puts earlier answers of an exercise into a question.
func recall(q string, answers []string) string {
	return back.ReplaceAllStringFunc(q, func(m string) string {
		if n, _ := strconv.Atoi(m[1 : len(m)-1]); n >= 1 && n <= len(answers) {
			return platform.Trunc(160, strings.TrimRight(answers[n-1], ". "))
		}
		return "…"
	})
}

func (s *service) answers(chat int64) []string {
	out := []string{}
	rs, _ := s.a.DB.All("SELECT text FROM lines WHERE chat_id=? AND role='you' ORDER BY id", chat)
	for _, r := range rs {
		out = append(out, r.S("text"))
	}
	return out
}

// reply stores what was said and answers it. emit receives the answer while it is written.
func (s *service) reply(x context.Context, c *ctx, ch Row, said string, emit func(string)) (Row, error) {
	said = strings.TrimSpace(said)
	if said == "" || len(said) > 8000 {
		return nil, platform.UserError("Write something, up to 8,000 characters.")
	}
	urgent := InDanger(said)
	if !urgent { // help is never refused because of a plan
		if err := s.a.CheckQuota(c.WSID(), "messages"); err != nil {
			return nil, err
		}
		s.a.Meter(c.WSID(), "messages", 1)
	}
	id := ch.I("id")
	if err := s.write(id, "you", "", said); err != nil {
		return nil, err
	}
	n := int(s.a.DB.Int("SELECT COUNT(*) FROM lines WHERE chat_id=? AND role='you'", id))
	text, kind, engine := "", "", "built-in"
	qs := lines(ch.S("questions"))
	step := ch.I("step")
	switch m := s.model(c.WS); {
	case urgent:
		text, kind = care, "care"
		emit(text)
	case len(qs) > 0 && step < int64(len(qs)):
		text, kind, engine = recall(qs[step], s.answers(id)), "exercise", "exercise"
		emit(text)
		step++
	case len(qs) > 0 && step == int64(len(qs)):
		text, kind, engine = strings.TrimSpace(ch.S("closing")), "summary", "exercise"
		for i, a := range s.answers(id) {
			if i < len(qs) {
				text += "\n\n" + recall(qs[i], s.answers(id)) + "\n» " + strings.ReplaceAll(a, "\n", "\n» ")
			}
		}
		text = strings.TrimSpace(text)
		emit(text)
		step++
	case m.Ready():
		out, err := m.Stream(x, s.prompt(c, ch), emit)
		text, engine = strings.TrimSpace(out), m.Name
		if err != nil && !errors.Is(err, context.Canceled) && x.Err() == nil {
			slog.Warn("model failed", "err", err)
			if text == "" {
				text, engine = "The connected model did not answer. "+Listen(said, n-1), "built-in"
				emit(text)
			}
		}
	default:
		text = Listen(said, n-1)
		emit(text)
	}
	if text != "" {
		if err := s.write(id, "candle", kind, text); err != nil {
			return nil, err
		}
	}
	if _, err := s.a.DB.Run("UPDATE chats SET updated_at=?,step=? WHERE id=?", platform.Now(), step, id); err != nil {
		return nil, err
	}
	out := Row{"chat": id, "reply": text, "kind": kind, "engine": engine}
	if urgent {
		out["helplines"], _ = s.a.DB.All("SELECT name,region,contact,url,hours FROM helplines WHERE workspace_id=? ORDER BY id LIMIT 8", c.WSID())
	} else if f := Suggest(said); f != "" && s.a.DB.Int("SELECT COUNT(*) FROM memories WHERE user_id=? AND workspace_id=? AND lower(text)=lower(?)", c.UID(), c.WSID(), f) == 0 {
		out["remember"] = f
	}
	return out, nil
}

func (s *service) talk(c *ctx) (string, Row, error) {
	d := Row{"Title": "Talk", "Styles": styles, "Q": c.F("q"), "Style": styles[0]}
	cs, err := s.a.DB.All(`SELECT id,title,exercise,updated_at FROM chats WHERE user_id=?1 AND workspace_id=?2 AND (?3='' OR title LIKE '%'||?3||'%' OR EXISTS(SELECT 1 FROM lines l WHERE l.chat_id=chats.id AND l.text LIKE '%'||?3||'%')) ORDER BY updated_at DESC, id DESC LIMIT 60`, c.UID(), c.WSID(), c.F("q"))
	if err != nil {
		return "", nil, err
	}
	d["Chats"] = cs
	if n := (Row{"n": c.F("chat")}).I("n"); n > 0 {
		ch, err := s.chat(c, n)
		if err != nil {
			return "", nil, err
		}
		ls, err := s.a.DB.All("SELECT * FROM lines WHERE chat_id=? ORDER BY id", n)
		if err != nil {
			return "", nil, err
		}
		qs := int64(len(lines(ch.S("questions"))))
		d["Title"], d["Chat"], d["Lines"], d["Style"], d["Of"], d["Step"] = ch.S("title"), ch, ls, style(ch.S("style")), qs, min(qs, ch.I("step"))
		for _, l := range ls {
			if l.S("kind") == "care" {
				d["Helplines"], _ = s.a.DB.All("SELECT * FROM helplines WHERE workspace_id=? ORDER BY id LIMIT 8", c.WSID())
			}
		}
	}
	t := time.Now().In(s.zone(c.UID()))
	hello := "Good evening"
	if t.Hour() < 5 {
		hello = "Still awake"
	} else if t.Hour() < 12 {
		hello = "Good morning"
	} else if t.Hour() < 18 {
		hello = "Good afternoon"
	}
	first, _, _ := strings.Cut(c.User.S("name"), " ")
	d["Hello"], d["Model"] = hello+", "+first, s.model(c.WS).Ready()
	d["Exercises"], _ = s.a.DB.All("SELECT id,name,about,minutes FROM exercises WHERE workspace_id=? AND status='active' ORDER BY id LIMIT 4", c.WSID())
	return "dash", d, nil
}

func (s *service) showExercise(c *ctx, e Row) error {
	return c.Render("exercise", Row{"Title": e.S("name"), "E": e, "Questions": lines(e.S("questions"))})
}

func (s *service) begin(c *ctx, e Row) (int64, error) {
	if e.S("status") != "active" {
		return 0, platform.UserError("This exercise is still a draft.")
	}
	ch, err := s.newChat(c, e.S("name")+", "+time.Now().In(s.zone(c.UID())).Format("2 January"), "listen")
	if err != nil {
		return 0, err
	}
	qs := lines(e.S("questions"))
	if _, err := s.a.DB.Run("UPDATE chats SET exercise=?,questions=?,closing=?,step=1 WHERE id=?", e.S("name"), strings.Join(qs, "\n"), e.S("closing"), ch.I("id")); err != nil {
		return 0, err
	}
	return ch.I("id"), s.write(ch.I("id"), "candle", "exercise", recall(qs[0], nil))
}

func (s *service) routes() {
	a := s.a
	// every member, viewers included, may talk: these records are personal
	a.Member("POST /app/talk", "viewer", func(c *ctx) error {
		var ch Row
		var err error
		if n := (Row{"n": c.F("chat")}).I("n"); n > 0 {
			ch, err = s.chat(c, n)
		} else if strings.TrimSpace(c.F("text")) == "" {
			err = platform.UserError("Write something first.")
		} else {
			ch, err = s.newChat(c, strings.Join(strings.Fields(c.F("text")), " "), c.F("style"))
		}
		live := strings.Contains(c.R.Header.Get("Accept"), "event-stream")
		fl, _ := c.W.(http.Flusher)
		ev := func(name string, v any) {
			b, _ := json.Marshal(v)
			fmt.Fprintf(c.W, "event: %s\ndata: %s\n\n", name, b)
			if fl != nil {
				fl.Flush()
			}
		}
		if live {
			c.W.Header().Set("Content-Type", "text/event-stream")
			c.W.Header().Set("Cache-Control", "no-cache")
			c.W.Header().Set("X-Accel-Buffering", "no")
			if err == nil {
				ev("chat", Row{"id": ch.I("id"), "title": ch.S("title")})
			}
		}
		var out Row
		if err == nil {
			out, err = s.reply(c.R.Context(), c, ch, c.F("text"), func(t string) {
				if live {
					ev("text", t)
				}
			})
		}
		if !live {
			if err != nil {
				return err
			}
			return c.Go(fmt.Sprintf("/app?chat=%d", ch.I("id")), "")
		}
		var ue platform.UserError
		switch {
		case errors.As(err, &ue):
			ev("problem", ue.Error())
		case errors.Is(err, platform.ErrNotFound):
			ev("problem", "This conversation does not exist any more.")
		case err != nil:
			slog.Error("talk", "err", err)
			ev("problem", "Something went wrong. Please try again.")
		default:
			ev("done", out)
		}
		return nil
	})
	a.Member("POST /app/chats/{id}", "viewer", func(c *ctx) error {
		ch, err := s.chat(c, c.ID("id"))
		if err != nil {
			return err
		}
		if c.F("delete") != "" {
			if _, err := a.DB.Run("DELETE FROM chats WHERE id=?", ch.I("id")); err != nil {
				return err
			}
			return c.Go("/app", "Conversation deleted.")
		}
		t := strings.TrimSpace(c.F("title"))
		if t == "" {
			t = ch.S("title")
		}
		if _, err := a.DB.Run("UPDATE chats SET title=?,style=? WHERE id=?", platform.Trunc(60, t), style(c.F("style")).S("key"), ch.I("id")); err != nil {
			return err
		}
		return c.Go("/app?chat="+ch.S("id"), "")
	})
	a.Member("POST /app/exercises/{id}/begin", "viewer", func(c *ctx) error {
		e, err := a.Record("exercises", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		id, err := s.begin(c, e)
		if err != nil {
			return err
		}
		return c.Go(fmt.Sprintf("/app?chat=%d", id), "")
	})
	a.Member("GET /app/memory", "viewer", func(c *ctx) error {
		rs, err := a.DB.All("SELECT * FROM memories WHERE user_id=? AND workspace_id=? ORDER BY id DESC", c.UID(), c.WSID())
		if err != nil {
			return err
		}
		return c.Render("memory", Row{"Title": "Memory", "Rows": rs, "Chats": a.DB.Int("SELECT COUNT(*) FROM chats WHERE user_id=? AND workspace_id=?", c.UID(), c.WSID())})
	})
	a.Member("POST /app/memory", "viewer", func(c *ctx) error {
		t := strings.TrimSpace(c.F("text"))
		if t == "" || len(t) > 500 {
			return platform.UserError("Write a note of up to 500 characters.")
		}
		if a.DB.Int("SELECT COUNT(*) FROM memories WHERE user_id=? AND workspace_id=?", c.UID(), c.WSID()) >= 500 {
			return platform.UserError("500 notes are the limit. Remove some first.")
		}
		if _, err := a.DB.Insert("memories", Row{"workspace_id": c.WSID(), "user_id": c.UID(), "text": t, "created_at": platform.Now()}); err != nil {
			return err
		}
		return c.Go("/app/memory", "Remembered.")
	})
	a.Member("POST /app/memory/{id}", "viewer", func(c *ctx) error {
		if _, err := a.DB.Run("DELETE FROM memories WHERE id=? AND user_id=? AND workspace_id=?", c.ID("id"), c.UID(), c.WSID()); err != nil {
			return err
		}
		return c.Go("/app/memory", "Forgotten.")
	})
	a.Member("POST /app/forget", "viewer", func(c *ctx) error {
		for _, t := range []string{"chats", "memories", "moods", "checkins"} {
			if _, err := a.DB.Run("DELETE FROM "+t+" WHERE user_id=? AND workspace_id=?", c.UID(), c.WSID()); err != nil {
				return err
			}
		}
		return c.Go("/app/memory", "Everything you wrote here is deleted.")
	})
	a.Member("GET /app/memory/export.json", "viewer", func(c *ctx) error {
		out := Row{}
		for k, q := range map[string]string{"memories": "SELECT text,created_at FROM memories WHERE user_id=? AND workspace_id=? ORDER BY id", "days": "SELECT day,score,note FROM moods WHERE user_id=? AND workspace_id=? ORDER BY day", "checkins": "SELECT at,days,question,active FROM checkins WHERE user_id=? AND workspace_id=? ORDER BY id", "conversations": "SELECT id,title,style,exercise,created_at FROM chats WHERE user_id=? AND workspace_id=? ORDER BY id"} {
			rs, err := a.DB.All(q, c.UID(), c.WSID())
			if err != nil {
				return err
			}
			if k == "conversations" {
				for _, r := range rs {
					r["lines"], _ = a.DB.All("SELECT role,text,created_at FROM lines WHERE chat_id=? ORDER BY id", r.I("id"))
				}
			}
			out[k] = rs
		}
		c.W.Header().Set("Content-Disposition", `attachment; filename="candle.json"`)
		return c.JSON(200, out)
	})
	a.Member("GET /app/days", "viewer", s.days)
	a.Member("POST /app/days", "viewer", func(c *ctx) error {
		n := Row{"n": c.F("score")}.I("n")
		if n < 1 || n > 5 {
			return platform.UserError("Choose how the day felt.")
		}
		day := time.Now().In(s.zone(c.UID())).Format("2006-01-02")
		if d := c.F("day"); d != "" {
			t, err := time.Parse("2006-01-02", d)
			if err != nil || d > day || time.Since(t) > 400*24*time.Hour {
				return platform.UserError("Choose a day in the past year.")
			}
			day = d
		}
		if _, err := a.DB.Exec("INSERT INTO moods(workspace_id,user_id,day,score,note,created_at) VALUES(?,?,?,?,?,?) ON CONFLICT(user_id,workspace_id,day) DO UPDATE SET score=excluded.score,note=excluded.note", c.WSID(), c.UID(), day, n, platform.Trunc(500, c.F("note")), platform.Now()); err != nil {
			return err
		}
		return c.Go("/app/days", "Saved.")
	})
	a.Member("GET /app/checkins", "viewer", func(c *ctx) error {
		rs, err := a.DB.All("SELECT * FROM checkins WHERE user_id=? AND workspace_id=? ORDER BY at", c.UID(), c.WSID())
		if err != nil {
			return err
		}
		return c.Render("checkins", Row{"Title": "Check-ins", "Rows": rs, "Zone": s.zone(c.UID()).String()})
	})
	a.Member("POST /app/checkins", "viewer", func(c *ctx) error {
		q, at, days := strings.TrimSpace(c.F("question")), c.F("at"), c.F("days")
		if _, err := time.Parse("15:04", at); err != nil {
			return platform.UserError("Choose a time.")
		}
		if q == "" || len(q) > 300 {
			return platform.UserError("Write a question of up to 300 characters.")
		}
		if days != "weekdays" && days != "weekends" {
			days = "every_day"
		}
		if a.DB.Int("SELECT COUNT(*) FROM checkins WHERE user_id=? AND workspace_id=?", c.UID(), c.WSID()) >= 10 {
			return platform.UserError("Ten check-ins are the limit.")
		}
		if _, err := a.DB.Insert("checkins", Row{"workspace_id": c.WSID(), "user_id": c.UID(), "at": at, "days": days, "question": q, "created_at": platform.Now()}); err != nil {
			return err
		}
		return c.Go("/app/checkins", "Check-in added.")
	})
	a.Member("POST /app/checkins/{id}", "viewer", func(c *ctx) error {
		q := "UPDATE checkins SET active=1-active WHERE id=? AND user_id=? AND workspace_id=?"
		if c.F("delete") != "" {
			q = "DELETE FROM checkins WHERE id=? AND user_id=? AND workspace_id=?"
		}
		n, err := a.DB.Changed(q, c.ID("id"), c.UID(), c.WSID())
		if err != nil {
			return err
		}
		if n == 0 {
			return platform.ErrNotFound
		}
		return c.Go("/app/checkins", "Saved.")
	})
	a.API("POST /api/v1/talk", "editor", func(c *ctx) error {
		var in struct {
			Text, Style string
			Chat        int64
		}
		if json.NewDecoder(c.R.Body).Decode(&in) != nil || strings.TrimSpace(in.Text) == "" {
			return platform.UserError("Send a JSON object with text.")
		}
		var ch Row
		var err error
		if in.Chat > 0 {
			ch, err = s.chat(c, in.Chat)
		} else {
			ch, err = s.newChat(c, in.Text, in.Style)
		}
		if err != nil {
			return err
		}
		out, err := s.reply(c.R.Context(), c, ch, in.Text, func(string) {})
		if err != nil {
			return err
		}
		return c.JSON(200, out)
	})
}

func (s *service) days(c *ctx) error {
	rs, err := s.a.DB.All("SELECT * FROM moods WHERE user_id=? AND workspace_id=? ORDER BY day DESC LIMIT 400", c.UID(), c.WSID())
	if err != nil {
		return err
	}
	by := map[string]Row{}
	for _, r := range rs {
		r["name"] = scores[min(5, max(1, r.I("score")))]
		by[r.S("day")] = r
	}
	now := time.Now().In(s.zone(c.UID()))
	grid, sum, n := []Row{}, int64(0), int64(0)
	for i := 27; i >= 0; i-- {
		t := now.AddDate(0, 0, -i)
		d := Row{"day": t.Format("2006-01-02"), "label": t.Format("Mon 2 Jan"), "num": t.Day(), "score": int64(0), "name": "Nothing logged"}
		if r := by[d.S("day")]; r != nil {
			d["score"], d["name"], d["note"] = r.I("score"), r.S("name"), r.S("note")
			sum, n = sum+r.I("score"), n+1
		}
		grid = append(grid, d)
	}
	usual := ""
	if n > 0 {
		usual = scores[(sum*10/n+5)/10]
	}
	notes := []Row{}
	for _, r := range rs {
		if r.S("note") != "" && len(notes) < 30 {
			t, _ := time.Parse("2006-01-02", r.S("day"))
			r["label"] = t.Format("Monday, 2 January")
			notes = append(notes, r)
		}
	}
	return c.Render("days", Row{"Title": "Days", "Grid": grid, "Notes": notes, "Today": by[now.Format("2006-01-02")], "Scores": scores[1:], "Usual": usual, "Logged": n})
}
