# dietopro-mcp

Ask your assistant about your current Dietopro Pacientes meal plan. This local
Model Context Protocol (MCP) server reads your plan, adds up ingredients and
compares nutrients. It cannot change your diet, send messages or order groceries.

The server uses an unofficial API that may change. It runs on macOS and Linux
over standard input and output (stdio). Each process serves one account.
Your assistant receives the tool results you request, which can include
sensitive diet information. Choose a client you trust.

## Build and sign in

Install [mise](https://mise.jdx.dev/), Git, Make and a C compiler for the Go race
detector. On macOS, the Xcode Command Line Tools include Make and a C compiler.
Run these commands from the repository root after reviewing the project files.

```sh
mise trust
make setup
make build
bin/dietopro-mcp login
bin/dietopro-mcp status
```

Setup installs the pinned Go toolchain, downloads dependencies and the linter,
and sets this repository's Git hooks path to `.githooks`. The pre-commit hook
runs `make check`. The binary also supports `version`. With no arguments it waits
for an MCP client.

Login prompts for your username and hides your password. It saves only the two
session tokens in `~/.config/dietopro-mcp/tokens.json` with mode `0600`.
Status checks access online. The server refreshes tokens automatically. If
Dietopro rejects the refresh, run `bin/dietopro-mcp login` again. Restart your
MCP clients after changing accounts to clear their cached plans.

## Connect an assistant

Run the command for your client from the repository root. The shell expands
`$PWD` to an absolute path, so the client can start the server from other
directories. Restart the client after registration or rebuilding.

### Codex

```sh
codex mcp add dietopro -- "$PWD/bin/dietopro-mcp"
```

### Claude Code

```sh
claude mcp add --scope user dietopro -- "$PWD/bin/dietopro-mcp"
```

To use an existing token file, set `DIETOPRO_TOKENS` to its absolute path for
both the CLI and the server. For example, from a development checkout with
a private token file, use one of these commands **instead of** the defaults.

```sh
export DIETOPRO_TOKENS="$PWD/.secrets/tokens.json"
bin/dietopro-mcp status
codex mcp add dietopro --env "DIETOPRO_TOKENS=$DIETOPRO_TOKENS" -- "$PWD/bin/dietopro-mcp"
claude mcp add --scope user dietopro -e "DIETOPRO_TOKENS=$DIETOPRO_TOKENS" -- "$PWD/bin/dietopro-mcp"
```

Never put token values in commands. Avoid running other clients that rotate the
same tokens without taking the server's file lock.

## What to ask

| Tool | Example |
| --- | --- |
| `get_week_overview` | Show my week with dish names and meal times. |
| `get_day` | What's for dinner tomorrow? |
| `get_dish` | How do I prepare that dish, and when else do I eat it? |
| `get_shopping_list` | Add up my weekday groceries for two people, skipping Wednesday dinner. |
| `find_food` | How much salmon do I need, and which dishes use it? |
| `get_nutrition` | Rank my lunches by protein and show the top three. |

The tools return JSON as text and structured data. Each response includes
`data`, `fetched_at` and `stale`. The server caches a plan in memory for 30
minutes. Change `DIETOPRO_CACHE_TTL` to a duration such as `10m` or `0s` in
your client's server environment. Use `refresh: true` on any tool to fetch
again. During a temporary outage the last plan may be returned with a warning.
Authentication failures require a working session.

### Days and meals

The current week repeats until the dietitian replaces it. Día 1 is Monday
and Día 7 is Sunday. Use strings such as `"1"`, `"miércoles"`, `"Friday"`,
`"today"`, `"tomorrow"` or `"yesterday"`. Relative days use Europe/Madrid.
Use `"this_weekend"` in a list of days for Saturday and Sunday.

Shopping, search and nutrition accept `days`, `meals` and `exclude`. Omit
filters to include everything. Use the Spanish display name or raw meal type
from the overview. If two meals share a name, use the raw type. For example,
pass these arguments to `get_shopping_list`.

```json
{
  "days": ["1", "2", "3", "4", "5"],
  "exclude": [{"day": "Wednesday", "meal": "cena"}],
  "servings": 2
}
```

The multiplier scales grams and supplement amounts. Household measures map
the original text to unscaled occurrence counts. Zero-gram ingredients marked
only “Al gusto” appear under `to_taste`. Hidden quantities and measures stay
hidden. Supplement units and recipe duration units are unconfirmed.

### Search and nutrition

Use Spanish search terms. The assistant can translate the question. Search
ignores accents and case. Set `field` to `ingredient`, `dish`, `group`,
`category`, `allergen` or `any`. A dish or allergen match includes every
ingredient in that dish. Use `require_ingredients` for multiple ingredients
in one dish and `exclude_foods` to skip matching dishes. Missing allergen
records leave allergen status unknown.

Nutrition covers prescribed dishes only. Supplements are excluded. Group by
`day`, `meal` or `dish` occurrence. Choose `sum`, `average`, `min_max`,
`ranking`, `contribution` or `macro_distribution`. For example, these arguments
rank lunches by protein.

```json
{"meals":["comida"],"group_by":"meal","operation":"ranking","rank_by":"protein_g","limit":3}
```

The default nutrients are `kcal`, `protein_g`, `carbs_g`, `fat_g` and `fiber_g`.
Use `nutrients` to request other keys from `get_dish`, such as `hierro`.
Micronutrients retain their source values without assumed units. Incomplete
totals omit the affected nutrient. Macro percentages estimate energy from
protein, carbohydrates and fat at 4, 4 and 9 kcal per gram respectively.

## Development and privacy

`make check` runs formatting checks, vet, lint, build, tests with coverage
and the race detector. Run `make test` or `make test-race` for individual
suites. GitHub Actions downloads dependencies separately, then runs the checks
with loopback networking only. No account or private recording is needed.
For an optional online vulnerability scan, run
`mise exec -- go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.

| Command | Network | Purpose |
| --- | --- | --- |
| `make record` | Dietopro | Save the plan privately and regenerate the fictional fixture after schema checks. |
| `make test-local` | Offline | Validate and parse the private recording. |
| `make fixtures` | Offline | Check the private recording and rebuild the fictional week. |
| `make update-golden` | Offline | Regenerate expected outputs for all six tools from the public fixture. Review the diff before committing. |
| `make test-live` | Dietopro | Run all six tools through the compiled binary and report counts without saving a plan. |

The two online commands use your configured session and may rotate tokens.
The raw response in `.recordings/plan.json` can contain contact and health
details. Keep it private. Never upload that directory, tokens, or real responses
to Git, logs, artifacts or caches. Unknown fields stop fixture generation.
The public week in `testdata/fixtures` comes entirely from fictional constants.
Recording never updates `testdata/golden`.

## Release downloads

When a release is available, download the matching archive and `SHA256SUMS`
from [GitHub Releases](https://github.com/ppicom/dietopro-mcp/releases).
Choose `darwin` for macOS or `linux` for Linux. Use `arm64` for Apple Silicon
or 64-bit ARM, and `amd64` for Intel or AMD x86-64. The macOS binaries are
unsigned and not notarized. Build from source if macOS blocks execution.

For example, after downloading the Apple Silicon archive for v0.1.0,
run these commands from the download directory. Stop if verification fails.

```sh
archive=dietopro-mcp_0.1.0_darwin_arm64.tar.gz
awk -v name="$archive" '$2 == name {print}' SHA256SUMS | shasum -a 256 -c - &&
  mkdir -p "$HOME/.local/bin" &&
  tar -xzf "$archive" -C "$HOME/.local/bin" dietopro-mcp &&
  "$HOME/.local/bin/dietopro-mcp" version
```

Use that absolute path in the login and registration commands above.
Reinstalling to the same location replaces the binary. Restart your clients.
See the [release guide](RELEASING.md) for version rules, dry runs and recovery.
