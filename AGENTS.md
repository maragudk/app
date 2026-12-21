## Specific instructions for this project

This is a web app for

### Running

Start the app with `make watch`. This watches for file changes and automatically rebuilds/restarts, so it doesn't need to be restarted manually. Logs are written to `app.log`.

### Access

You can access the app in a browser using your "playwright-cli" skill. Each checkout gets its own port, so find the URL in the "Starting server" line in `app.log`.
You can access the SQLite database directly using `sqlite3 app.db`. ALWAYS run `pragma foreign_keys = 1;` as the first statement after connecting.

## Memory

Agent memory for this project. Use the `memory` skill before adding, changing, or removing entries.

### This repository is a template, not a deployed app

`maragudk/app` is an app template and isn't deployed anywhere, so changes need no deployment steps, secrets, or migration notes (Markus, 2026-12-21). An app created from the template inherits this file: there, delete this entry.
