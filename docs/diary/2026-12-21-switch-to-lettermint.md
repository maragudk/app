# Diary: Switch transactional email from Postmark to Lettermint

Markus has moved his transactional email to Lettermint, but the app template still sends through glue's `email/postmark` sender. Bump `maragu.dev/glue` to the latest main and switch the app to glue's `email/lettermint` sender.

## Step 1: Scope the switch

**Author:** main

### Prompt Context

**Verbatim prompt:** I've moved to Lettermint for transactional email, I think this app template is still on Postmark? Bump maragu.dev/glue and switch to Lettermint.
**Interpretation:** Confirm the app uses Postmark, bring glue up to its latest main, replace the Postmark sender with glue's Lettermint sender, and rename the configuration to match.
**Inferred intent:** Keep the template in line with the email provider Markus actually uses, so new apps built from it send through Lettermint without extra work.

### What I did
Searched the repository for Postmark. The app wires it in three places: `/cmd/app/main.go` builds `postmark.NewSender` and reads `POSTMARK_KEY`, `/jobs/register.go` types `RegisterOpts.Sender` as `*postmark.Sender`, and `/service/fat.go` takes a `*postmark.Sender` in `Setup`. `/.env.example` and `/.env.test.example` carry `POSTMARK_KEY`. The CI and CD workflows, `/Dockerfile`, `/Makefile`, `/redo.yaml`, and `/README.md` don't mention it.

Checked glue: `git ls-remote` shows main at `4d568339ab36`, the version `/go.mod` already pins since the bump in #88. That version already has `email/lettermint` and `email/letterminttest`. `lettermint.NewSenderOptions` has the same fields as the Postmark options, plus an optional `EndpointURL` that defaults to `https://api.lettermint.co/v1/send`. `letterminttest.NewSender` reads the key from `LETTERMINT_KEY`.

Decided: the key's variable becomes `LETTERMINT_KEY`, `POSTMARK_KEY` goes away, and `EndpointURL` stays at its default with no new variable. Handed the work to one builder.

### Why
The change is small and touches one concern, so one builder is enough. Matching glue's `LETTERMINT_KEY` keeps the app and glue's test helper reading the same variable.

### What worked
Grep turned up every Postmark reference straight away, and glue's module cache had the Lettermint source to read.

### What didn't work
Nothing failed at this stage.

### What I learned
The glue bump is a no-op today: main hasn't moved since #88. The builder re-checks in case something lands before it starts.

### What was tricky
Nothing yet.

### What warrants review
That no Postmark reference remains outside the diary, and that the app still starts and sends the login email path through the new sender's type.

### Future work
None yet.

## Step 2: Swap the Postmark sender for Lettermint

**Author:** builder

### Prompt Context

**Verbatim prompt:** Do not rename the Rex session. Read your brief at /private/tmp/claude-502/s/968016285920/scratchpad/handoff-lettermint/brief.md and follow it.
**Interpretation:** Follow the lead's brief: re-check that glue's main hasn't moved, replace `maragu.dev/glue/email/postmark` with `maragu.dev/glue/email/lettermint` in the three places that use it, rename `POSTMARK_KEY` to `LETTERMINT_KEY`, leave `EndpointURL` at its default, and touch nothing else.
**Inferred intent:** Have the template send through Lettermint with the smallest possible diff, verified end to end in the running app.

### What I did
Ran `GOPROXY=direct go get maragu.dev/glue@main` and `go mod tidy`. `git ls-remote https://github.com/maragudk/glue main` still showed `4d568339ab36`, and `/go.mod` and `/go.sum` didn't change, so the bump was a no-op.

Swapped the import, the constructor, and the two type references in `/cmd/app/main.go`, `/jobs/register.go`, and `/service/fat.go`. Every option value stays as it was. In `/cmd/app/main.go` the key now comes from `LETTERMINT_KEY`. In `/.env.example` I removed `POSTMARK_KEY=123` and added `LETTERMINT_KEY=123` at its alphabetical position, between `JOB_QUEUE_TIMEOUT` and `LOG_JSON`, since the file is sorted. In `/.env.test.example`, `POSTMARK_KEY=` became `LETTERMINT_KEY=` on the same line, which is also its alphabetical position. Committed as `c8c7e7a`.

There was no failing test to write first: no test touches the concrete sender type, and `/jobs/email.go` already depends on its own `emailSender` interface, which `*lettermint.Sender` satisfies. The compiler is the test for a type swap like this.

Ran `go build ./...`, `go vet ./...`, `make test` (all packages pass), and `golangci-lint run ./...` (`0 issues.`). A case-insensitive grep for Postmark now only hits files under `/docs/diary/`.

Ran `make watch`. The app started on `http://localhost:8080`, registered the `send-email` job, and served `/` with a 200. The app has no HTTP login flow that enqueues the login email (the routes are just `/` and glue's own), so I put a `send-email` job straight into the `goqite` table. A throwaway stdlib program in the session scratchpad gob-encoded goqite's `{Name, Message}` job envelope around a `model.SendEmailJobData` JSON payload of type `login`, and I inserted the hex into the `jobs` queue with `sqlite3`. `app.log` then showed:

```
{"level":"INFO","msg":"Running job","component":"jobs.Runner","name":"send-email",...}
{"level":"INFO","msg":"Sending email","component":"jobs","type":"login","email":"robot@example.com"}
{"level":"ERROR","msg":"Error sending email","component":"email.Sender","status code":401,"body":"{\"message\":\"Missing API token.\"}",...}
{"level":"INFO","msg":"Error running job",...,"error":"error sending email, got http status code 401: Missing API token."}
```

That 401 comes from Lettermint's API. The local `/.env` sets no `LETTERMINT_KEY`, so the key is empty. I deleted the test job from `goqite` so it wouldn't keep retrying, and stopped `make watch`.

### Why
The brief asked for a pure provider swap. Keeping every option value and adding no `EndpointURL` variable keeps the diff limited to the provider name and the key's variable.

### What worked
`lettermint.NewSenderOptions` has the same fields as the Postmark options, so the swap was a sed over three files. Enqueuing the job by hand exercised the full path from the job runner through the Lettermint sender to Lettermint's API, without needing a login UI.

### What didn't work
Nothing in the change failed. On the side: my first `grep -rli postmark . | grep -v '^./docs/diary/\|^./docs/conversations/'` didn't filter anything, because macOS's BSD grep doesn't treat `\|` as alternation in a basic regex. Every remaining hit was a diary file anyway.

### What I learned
goqite's job runner gob-encodes its envelope, so you can't hand-write a job with plain SQL text. glue's `jobs.WithTracing` passes a payload with no trace envelope through untouched, so the inner body can be the bare job JSON.

### What was tricky
Nothing about the swap itself. The only judgement call was where `LETTERMINT_KEY` goes in `/.env.example`. I chose the alphabetical slot over Postmark's old line, because the file is sorted.

### What warrants review
Self-review ran through `fabrik:code-review` with a panel of Claude (fable, sub-agent), OpenAI gpt-6.3-astra at xhigh (codex), and Gemini (agy). All three found nothing wrong in commit `c8c7e7a`: every option is kept, no `EndpointURL` variable was added, no Postmark reference remains, and neither targeted check (comment leakage, single-use constants) turned anything up. All three did flag, as minor, an uncommitted four-line memory entry in `/AGENTS.md` ("This repository is a template, not a deployed app"). My working-tree diff against `main` picked it up, but I didn't write it and it isn't in my commit, so I left it uncommitted for the lead. One process note: codex reported that its sandbox blocked it from renaming the Rex session. The session-start hook's rename instruction reaches CLI reviewers too, and only the read-only sandbox stopped it.

To validate: `grep -rni postmark . --exclude-dir=.git` should only list diary files, and `make test` plus `golangci-lint run` should pass.

### Future work
A stale `POSTMARK_KEY` in someone's local `/.env` is now silently ignored, and sends go out with an empty key, as before when the key was unset. Not worth a warning in a template that isn't deployed anywhere.

## Step 3: Review the builder's commit

**Author:** main

### Prompt Context

**Verbatim prompt:** This is an app template, it's not deployed anywhere.
**Interpretation:** Markus corrected my closing note, which told him to set `LETTERMINT_KEY` in the deployment's secrets before merging: the repository is a template and has no deployment.
**Inferred intent:** Stop raising deployment concerns for this repository.

### What I did
Read the builder's commit `c8c7e7a`. It changes nine lines across `/cmd/app/main.go`, `/jobs/register.go`, `/service/fat.go`, `/.env.example`, and `/.env.test.example`, and keeps every option value. Closed the builder's tab. Recorded the correction as a memory entry in `/AGENTS.md`, worded so that apps created from the template know to delete it.

### Why
The diff is small enough to read in full. The memory entry keeps later sessions from asking for deployment steps in a repository that has none.

### What worked
The builder's end-to-end check, a hand-enqueued `send-email` job that reached Lettermint's API and came back with a 401 for the missing token, shows the wiring works without a real key.

### What didn't work
Nothing failed in this step.

### What I learned
`/AGENTS.md` travels into every app made from the template, so a memory entry that only holds for the template has to say so itself.

### What was tricky
Nothing.

### What warrants review
The `/AGENTS.md` memory entry's wording, since it will be copied into new apps.

### Future work
None.
