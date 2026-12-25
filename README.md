<p align="center"><img src="web/static/icon.svg" width="72" alt="Candle logo"></p>
<h1 align="center">Candle: Pi AI alternative in Go</h1>
<p align="center">A self-hosted personal companion for thinking out loud, with a memory each person controls.<br>Full source code: public site, user panel, team roles, billing, support desk and admin.</p>

![A conversation in Candle](docs/screenshots/talk.jpg)

## What it does

Write or say what is on your mind. Candle answers briefly, asks one question at a time and keeps the conversation private to you.

- **Conversations** with answers shown while they are written, search, titles and five styles: listen, think along, coach, explain and practise a talk
- **Memory by consent**: Candle offers to remember a fact, and keeps it only after you agree
- **Guided exercises**: empty your head, make a decision, prepare a hard talk, end the day, or your own questions, with a summary at the end
- **Days**: log how a day felt and see four weeks as a row of candles
- **Check-ins**: a question at a time you choose, in your own time zone
- **Voice in the browser**: microphone button and answers read aloud
- **Care answer**: when a message contains phrases that suggest danger, Candle shows your helplines at once instead of a generated answer
- **Your data**: download everything as JSON or delete it with one button

Speech recognition runs in the browser and needs Chrome, Edge or Safari; some browsers send the sound to their maker's servers.

## Screenshots

| New conversation | Guided exercise |
| --- | --- |
| ![New conversation](docs/screenshots/new.jpg) | ![Guided exercise](docs/screenshots/exercise.jpg) |

| Days | Memory |
| --- | --- |
| ![Days](docs/screenshots/days.jpg) | ![Memory](docs/screenshots/memory.jpg) |

| Helplines in a hard moment | Check-ins |
| --- | --- |
| ![Care answer with helplines](docs/screenshots/care.jpg) | ![Check-ins](docs/screenshots/checkins.jpg) |

| Public site | Mobile |
| --- | --- |
| ![Home page](docs/screenshots/home.jpg) | <img src="docs/screenshots/mobile.jpg" width="260" alt="Conversation on a phone"> |

## API example

```bash
curl -X POST http://127.0.0.1:8080/api/v1/talk \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"text": "I have to decide something", "style": "think"}'
```

The answer contains `chat`, `reply` and `kind`. Send `chat` with the next message to continue. When `kind` is `care`, show the `helplines` from the answer.

Add an exercise for everyone in the workspace:

```bash
curl -X POST http://127.0.0.1:8080/api/v1/exercises \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"name": "Weekly review", "minutes": 6, "status": "active",
       "questions": "What moved forward?\nWhat got stuck?\nWhat about “{1}” do you want to repeat?"}'
```

## Business features in every workspace

| Area | What is included |
| --- | --- |
| Public site | Home, features, pricing, about, FAQ, blog, contact, status, API docs, terms, privacy, sitemap |
| Accounts | Sign-up, sign-in, password reset, device list, rate limits |
| Teams | Several workspaces per user, email invitations, seat limits |
| Billing | Plans with enforced limits, invoices, manual payment approval, Stripe Checkout with signed webhooks |
| Support | Ticket threads between customers and staff |
| API | REST API, scoped keys (read-only or read and write), 120 requests a minute per key |
| Data | Search, filters and CSV export in every module |
| Administration | Users, workspaces, invoices, support desk, messages, blog, email log, audit log, settings |
| Live updates | Notifications over server-sent events |

## Roles

| Role | Access |
| --- | --- |
| Owner | Everything in the workspace, including plan and payments |
| Manager | Team, helplines, API keys, model connection, activity log |
| Editor | Create and change shared exercises |
| Viewer | Talk, do exercises, keep private notes and days; read shared records |
| Support (platform) | Users and workspaces (read), tickets, contact messages |
| Administrator (platform) | The whole installation |

No role, including owner and administrator, can open the conversations, notes, days or check-ins of another person in the app.

## Quick start

You need Go 1.27 or newer, or Docker.

```bash
git clone https://github.com/imranbru99/pi-ai-alternative-source-code.git
cd pi-ai-alternative-source-code
go run . -demo
```

Open http://127.0.0.1:8080 and sign in with `owner@demo.test` and `demo-pass-2026`. The same password works for `admin@`, `support@`, `manager@`, `editor@` and `viewer@demo.test`. The `-demo` flag is for local testing only.

### Production

```bash
cp .env.example .env
# set BASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD in .env
docker compose up -d --build
```

Put a reverse proxy with HTTPS in front of port 8080 and set `TRUST_PROXY=true` in `.env`, so that limits count each visitor and not the proxy. The proxy has to add the visitor's address to `X-Forwarded-For`, and port 8080 should be reachable only through it. Back up the `data` volume: it holds the database and the encryption key.

## Connecting a language model

Open conversation works best with a model. Candle uses any endpoint that follows the OpenAI chat completions format (OpenAI, OpenRouter, Groq, vLLM, Ollama and others) and shows the answer while it is written. The model receives the recent messages of the conversation, the chosen style, the time, the name of the person and the notes the person asked Candle to remember. Without a model, a simple built-in listener answers with short questions in English; exercises, days, memory and check-ins do not need one.

Set it for the whole server with `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`, or per workspace under **Settings**. Keys are stored encrypted with AES-GCM.

To let workspaces use a model on a private address, set `ALLOW_PRIVATE_NETWORK=true`. It is off by default so that users cannot reach your internal network.

## Technology

- Go with the standard library HTTP server, router and templates
- SQLite in WAL mode through a pure Go driver, so there is no CGO and no separate database
- Server-rendered pages with a small amount of plain JavaScript, no front-end build step
- One binary with every template and asset embedded
- PBKDF2 password hashing, cross-origin request protection, content security policy, private-address blocking for outgoing requests

```
main.go              start-up and shutdown
internal/platform    accounts, roles, billing, support, administration, module engine
internal/agent       model client and network safety
internal/app         product modules
web                  templates, styles, scripts
```

Run the checks with `go vet ./... && go test ./...`.

## Known limits

- One server process per database. SQLite suits small and medium teams, not multi-server clusters.
- Paid plans last one month and are renewed by a new payment. There is no automatic card renewal.
- The Docker files are provided as a starting point and were not run in the release checks.
- Stripe and email need your own accounts and keys. Test them with your credentials before launch.
- The terms and privacy pages are templates and need legal review.

## License

[MIT](LICENSE)

Candle is an independent project with its own code and design. It is not affiliated with, endorsed by or derived from Pi or Inflection AI. That name is used only to describe the kind of software this is an alternative to.

Candle is not a medical device, a therapist or an emergency service. The check for danger is a list of English phrases and will miss messages. Review the helplines for your country before you invite people.

## Contact

Built and maintained by **Imran Ahmed**. For custom development, installation, integrations or a tailored version of this project:

- Contact: https://imrandev.bd/contact
- Website: https://imrandev.bd
- GitHub: https://github.com/imranbru99
