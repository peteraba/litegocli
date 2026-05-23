# litegocli

A snappy, single-binary SQLite explorer for the terminal — inspired by
[litecli](https://litecli.com/) but written from scratch in Go.

- Pure-Go [`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite) for local files — no
  CGO, no `gcc`, no shared libraries. `go install` and ship.
- [Turso](https://turso.tech/) support: remote REPL over libSQL, or local-first sync with `.push` / `.pull`.
- Context-sensitive autocompletion (tables, columns, keywords, favourites)
  with fuzzy matching à la litecli.
- Live SQL syntax highlighting using [Chroma](https://github.com/alecthomas/chroma),
  with Pygments-compatible style names (`monokai`, `vim`, `native`,
  `friendly`, ...).
- Multi-line input, persistent history, Fish-style history suggestions, and a
  configurable prompt template.
- Many output formats out of the box: `ascii`, `psql`, `grid`, `fancy_grid`,
  `markdown`, `github`, `vertical`, `csv`, `tsv`, `json`.
- Familiar litecli specials (`\T`, `\G`, `\f`/`\fs`/`\fd`, `\dt`, `\?`) and
  SQLite dot-commands (`.tables`, `.schema`, `.indexes`, `.databases`,
  `.read`, `.export`, `.timer`, `.browse`, `.styles`).
- INI configuration at `~/.config/litegocli/config`, mostly compatible with the
  upstream `litecli` file.
- Bonus: a small [`bubbletea`](https://github.com/charmbracelet/bubbletea)
  schema browser triggered by `.browse`.

## Installation

```bash
go install github.com/peter/litegocli@latest
```

…or build from a clone:

```bash
git clone https://github.com/peter/litegocli
cd litegocli
make build
```

The binary lands at `./litegocli` and has no runtime dependencies.

## Usage

```bash
# Interactive REPL against an existing database
litegocli path/to/data.db

# Or start fresh in memory
litegocli

# Run a single statement and exit
litegocli -e "SELECT name FROM sqlite_master WHERE type='table'" path/to/data.db

# Pipe scripts in
cat queries.sql | litegocli path/to/data.db

# Pick a different table format on the fly
litegocli -t fancy_grid data.db
litegocli -t json   -e "SELECT * FROM customers" data.db
```

### Turso

litegocli can connect to [Turso](https://turso.tech/) in two ways:

**Remote** — query Turso Cloud directly (good when you do not have a local database file):

```bash
export TURSO_DATABASE_URL="libsql://mydb-org.turso.io"
export TURSO_AUTH_TOKEN="…"

litegocli --url "$TURSO_DATABASE_URL" --auth-token "$TURSO_AUTH_TOKEN"

# Or pass the URL as the positional argument (auto-detected)
litegocli "libsql://mydb-org.turso.io?authToken=$TURSO_AUTH_TOKEN"

# With only env vars and no positional arg
litegocli
```

**Local + sync** — work on a local file and sync explicitly with Turso Cloud:

```bash
litegocli --sync ./app.db \
  --remote-url "$TURSO_DATABASE_URL" \
  --auth-token "$TURSO_AUTH_TOKEN"

# Inside the REPL after making changes:
.push
.pull
```

Prefer sync when you want offline-capable, low-latency reads and writes; prefer remote when you cannot store a local file (e.g. ephemeral environments).

Some SQLite shell features behave differently on remote databases (`ATTACH`, `VACUUM`, certain `PRAGMA`s). `.read` and `.export` still work — they execute SQL over the connection.

The Turso sync driver (`tursogo`) bundles platform libraries, so release binaries are larger than the SQLite-only build. Builds remain CGO-free.

The first launch creates an annotated config file at
`~/.config/litegocli/config` — edit it to taste, or override individual options
per-invocation via the flags listed below.

## Command-line flags

| Flag                 | Description                                                  |
| -------------------- | ------------------------------------------------------------ |
| `-e, --execute`      | Run the given SQL (`;`-separated) and exit.                  |
| `-t, --table-format` | Override `table_format` (e.g. `psql`, `markdown`, `json`).   |
| `-s, --syntax-style` | Override `syntax_style` (e.g. `monokai`, `native`).          |
| `--no-pager`         | Disable the pager regardless of `enable_pager`.              |
| `--vi`               | Force vi-style key bindings (default: emacs).                |
| `--config FILE`      | Load an alternate config file.                               |
| `--audit-log FILE`   | Append every executed statement to `FILE`.                   |
| `--url URL`          | Remote Turso/libSQL URL (see Turso section).                 |
| `--auth-token TOKEN` | Auth token for remote or sync (or `TURSO_AUTH_TOKEN`).         |
| `--sync`             | Open a local file with Turso sync (`.push` / `.pull`).       |
| `--remote-url URL`   | Remote URL for `--sync` (or `TURSO_DATABASE_URL`).           |
| `--version`, `--help`| Self-explanatory.                                            |

## REPL cheat sheet

| Keystroke / Command   | What it does                                                |
| --------------------- | ----------------------------------------------------------- |
| `Tab`                 | Trigger / cycle completions                                 |
| `Up` / `Down`         | History navigation                                          |
| `Ctrl-R`              | Reverse-incremental history search                          |
| `Right` / `Ctrl-F`    | Accept the Fish-style ghost suggestion                      |
| `Ctrl-D`              | Exit (also `\q`, `.quit`, `exit`)                           |
| `;` (end of buffer)   | Execute the buffered SQL                                    |
| `\G`                  | Execute the buffered SQL in vertical (one-column-per-line) mode |
| `\T <format>`         | Change the table output format for this session             |
| `\dt`                 | List tables (alias: `.tables`)                              |
| `\f`                  | List favourites                                             |
| `\fs <name> <sql>`    | Save a favourite query (use `$1`, `$2`, … for arguments)    |
| `\fd <name>`          | Delete a favourite                                          |
| `\f <name> [args…]`   | Run a favourite, substituting positional arguments          |
| `\?`                  | Show the full list of specials                              |
| `.schema [name]`      | `CREATE` statements for the named (or all) tables/views     |
| `.indexes [table]`    | List indexes                                                |
| `.read file.sql`      | Execute every statement in `file.sql`                       |
| `.export csv FILE SQL`| Run `SQL` and write the result to `FILE` (also `tsv`/`json`)|
| `.timer on\|off`      | Toggle the `Time: …` footer                                 |
| `.browse`             | Open the schema browser (bubbletea TUI)                     |
| `.styles`             | List the syntax highlighting styles Chroma knows about      |
| `.push`               | Push local changes to Turso Cloud (`--sync` mode only)      |
| `.pull`               | Pull remote changes into the local database (`--sync` only) |
| `pager [cmd]`         | Show / change / re-enable the pager                         |
| `nopager`             | Disable the pager                                           |

The prompt template understands the litecli escapes: `\d` (database name),
`\D` (full date), `\R`/`\r` (24h / 12h time), `\m` (minutes), `\s` (seconds),
`\P` (AM/PM), `\n` (newline).

## Configuration

The config file is INI and lives at `~/.config/litegocli/config`. A bare-bones
example:

```ini
[main]
table_format        = psql
syntax_style        = monokai
key_bindings        = emacs
multi_line          = True
destructive_warning = True
enable_pager        = True
prompt              = '\d> '
prompt_continuation = '-> '
auto_vertical_output = False
keyword_casing      = upper
# audit_log = ~/.litegocli-audit.log

[favorite_queries]
greet     = SELECT 'hello, ' || '$1';
customers = SELECT * FROM customers ORDER BY id;
```

Most keys mirror litecli's; differences:

- `syntax_style` values come from Chroma (`.styles` lists them).
- `table_format` adds `json` and uses go-pretty style names; the supported
  set is shown in `--help`.
- The colour section (`[colors]`) from litecli is not interpreted yet (PRs
  welcome).

## Sample database

`testdata/sample.sql` ships a tiny customers/orders schema you can load with:

```bash
litegocli mydb.sqlite < testdata/sample.sql
litegocli mydb.sqlite -e "SELECT c.name, SUM(o.total) FROM customers c JOIN orders o ON o.customer_id = c.id GROUP BY 1 ORDER BY 2 DESC"
```

## Development

```bash
make test         # go test ./...
make vet          # go vet ./...
make build        # static binary at ./litegocli
make run          # build + open a fresh :memory: REPL
make tidy         # go mod tidy
```

## License

MIT — see [LICENSE](LICENSE).
