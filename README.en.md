<div align="center">

<img src=".github/assets/hero.en.svg" alt="Musubi (結び): persistent memory for AI agents. MCP server in Go, local-first and model-free." width="100%">

[![Release](https://img.shields.io/github/v/release/codeabraham16/musubi?sort=semver&style=flat-square&labelColor=0C1020&color=6366F1)](https://github.com/codeabraham16/musubi/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/codeabraham16/musubi/ci.yml?branch=main&style=flat-square&labelColor=0C1020&label=CI)](https://github.com/codeabraham16/musubi/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/codeabraham16/musubi?style=flat-square&labelColor=0C1020&color=22D3EE&logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/github/license/codeabraham16/musubi?style=flat-square&labelColor=0C1020&color=98A0C0)](LICENSE)
[![Commits on main since the latest release](https://img.shields.io/github/commits-since/codeabraham16/musubi/latest?style=flat-square&labelColor=0C1020&color=98A0C0)](https://github.com/codeabraham16/musubi/commits/main)

<strong>English</strong> · <a href="README.md">Español</a> · <a href="CHANGELOG.md">Changelog</a>

</div>

**Musubi** is an **MCP (Model Context Protocol)** server written in Go that gives an AI agent
**persistent, token-efficient memory**. It stores what a project learns —decisions, conventions,
bugs, code gists—, retrieves it by keyword, semantic similarity or knowledge graph, and injects
into the agent **only what's relevant and only what's new** on each turn.

Everything runs **local-first**: memory lives in a SQLite database inside `.musubi/`, with no
mandatory external services. The core is **model-free**: it runs no inference and spends no money —
token optimization, ranking and skill resolution are deterministic and offline.

---

## What's new

<!-- novedades:inicio -->

**[v0.151.0](https://github.com/codeabraham16/musubi/releases/tag/v0.151.0)** · Dec 24, 2026

- Moving files through the fleet: send a file to a machine or fetch one, up to 100 MB, always in a fixed delivery folder. It takes two locks: the machine must allow it (`musubi fleet-caps`) and the person must hold the grant (`files:put` or `files:get`). The agent does not trust the brain: it picks the folder itself, re-checks the name and the hash, never overwrites a file and never follows links that point outside.
- Reading a machine's history without being able to operate it: the `audit` capability and the `musubi_fleet_grants` tool, which says what each credential can do on each machine.
- `vive_en` in `principals.yaml`: which machine the user of each key runs on, so the panel can show where each order came from.
- The release ships a 32-bit Linux ARM binary, so the time-clock Raspberry Pi now updates with `musubi update`.

And everything else, in the [CHANGELOG](https://github.com/codeabraham16/musubi/blob/v0.151.0/CHANGELOG.md#01510---2026-12-24)

**[v0.150.0](https://github.com/codeabraham16/musubi/releases/tag/v0.150.0)** · Dec 21, 2026

- `musubi update` no longer downgrades: it installs a release only if it is newer than the running binary, and `musubi update --help` prints the help instead of updating. It gains `--check`, which says what it would do without downloading anything, and `--force`.
- When the control room works on a Windows fleet PC, it now shows: a small card in the top-right corner, once per batch, and a green dot in the tray only while commands are running.
- A fleet machine's tags can be fixed with `musubi_fleet_rename`, without unenrolling it or losing its history.
- Go 1.26.12 and `golang.org/x/net` v0.64.0: they close four `net/http` and `x/net` vulnerabilities flagged by `govulncheck`.

And everything else, in the [CHANGELOG](https://github.com/codeabraham16/musubi/blob/v0.150.0/CHANGELOG.md#01500---2026-12-21)

**[v0.149.0](https://github.com/codeabraham16/musubi/releases/tag/v0.149.0)** · Nov 6, 2026

- Musubi stops OFFERING a skill catalog the agent almost never picks —measured: `loaded=0` across 402 turns— and starts DEMANDING the one the task needs. When the model-free reflex finds no strong skill match, the consciousness engine —served from the central brain; the local daemon falls back to a no-op— looks at the catalog and, if the task demands a skill, prepends an imperative order onto the recall response that already happens ("load skill `X` now, for this") instead of delegating the choice. It ships off by default behind an A/B, because turning on consciousness costs: four brakes inherited from the recall judge cap spend at one engine call per recall at most, and on engine failure, timeout or exhausted quota it degrades best-effort without breaking recall. It bills the subscription via the proxy, never dollars.

And everything else, in the [CHANGELOG](https://github.com/codeabraham16/musubi/blob/v0.149.0/CHANGELOG.md#01490---2026-11-06)

_The changelog is written in Spanish._

<!-- novedades:fin -->

---

## Table of contents

- [What's new](#whats-new)
- [Why Musubi](#why-musubi)
- [Architecture](#architecture)
- [Quick start](#quick-start)
- [Installation](#installation)
- [How it works](#how-it-works)
- [Capabilities](#capabilities)
  - [Memory and retrieval](#memory-and-retrieval)
  - [Token governor](#token-governor)
  - [Skills: project + marketplace](#skills-project--marketplace)
  - [Workflow orchestration](#workflow-orchestration)
- [MCP tools](#mcp-tools)
- [Configuration](#configuration)
- [CLI reference](#cli-reference)
- [Semantic search (embeddings)](#semantic-search-embeddings)
- [Development](#development)
- [Status and roadmap](#status-and-roadmap)
- [Documentation](#documentation)

---

## Why Musubi

| Capability | What it does |
|---|---|
| **Persistent memory** | Observations, facts (graph) and code gists that survive across sessions, in local SQLite. |
| **Hybrid retrieval** | Full-text (FTS5), semantic similarity (IVF vector index at scale) and graph traversal — combinable. |
| **Token-efficient** | Session governor: it measures **every** surface it injects, bounds them by budget, and injects by **delta** (only what's new). Model-free. |
| **Automatic skills** | Detects the stack and generates project skills; discovers community Agent Skills filtered by your stack. |
| **Model-free orchestration** | Resumable DAG workflow engine (conditions, loops) and a multi-agent blackboard — Musubi sequences, the agent executes. |
| **Local-first & private** | No mandatory external services. Optional embeddings (local Ollama or OpenAI-compatible). The secret never touches the YAML. |
| **Zero friction** | One command (`musubi agente instalar`) makes Musubi active in all your projects; `musubi setup` wires a single one. Idempotent. |

---

## Architecture

```mermaid
flowchart LR
    subgraph CC["Claude Code"]
        direction TB
        H1["SessionStart"]
        H2["UserPromptSubmit"]
        H3["PreToolUse<br/>(Read · edit)"]
        H4["PreCompact"]
        H5["Stop"]
    end
    subgraph M["Musubi · Go daemon"]
        direction TB
        RPC["JSON-RPC 2.0 / stdio<br/>94 MCP tools"]
        COG["skill resolver · graph<br/>token governor<br/>conflicts · workflows"]
    end
    DB[("SQLite<br/>local-first")]

    H1 -- "detect" --> RPC
    H2 -- "turn" --> RPC
    H3 -- "precheck" --> RPC
    H4 -- "precompact" --> RPC
    H5 -- "capture" --> RPC
    RPC --> COG
    COG -- "save / recall" --> DB
    DB -- "gist · delta" --> CC

    classDef cc fill:#121734,stroke:#2A335C,color:#E9ECF7;
    classDef mm fill:#182042,stroke:#6366F1,color:#E9ECF7;
    classDef db fill:#121734,stroke:#22D3EE,color:#E9ECF7;
    classDef nd fill:#0C1020,stroke:#2A335C,color:#E9ECF7;
    class CC cc; class M mm; class DB db;
    class H1,H2,H3,H4,H5,RPC,COG nd;
    linkStyle default stroke:#6366F1,stroke-width:1.5px;
```

Five hooks feed the daemon; the daemon speaks MCP and persists everything to SQLite. What flows
back to the agent (code gist, per-turn context) is **measured** and injected as a **delta** — only
what's new relative to the previous turn.

---

## Quick start

```bash
musubi agente instalar   # once per machine: Musubi active in ALL your projects
```

Installs Musubi as a Claude Code plugin (`~/.claude/skills/musubi/`). From the next session on, in
any git repo the agent has Musubi's memory, tools and skills with no per-project setup: the memory
is created on its own at the repo root, with its own `.gitignore` so `git status` stays clean.
Outside a repo —your home, a loose folder— Musubi stays inert and creates nothing. Where a repo
already has its own wiring (`musubi setup`), the plugin steps aside and that repo keeps working as
before. `musubi agente estado` tells you whether the plugin matches the binary; `musubi agente
quitar` removes it.

The install also sets Claude Code **permissions** in `~/.claude/settings.json`, so the agent uses
Musubi without asking you to confirm every call: Musubi's servers are allowed, and the tools that act
**on another fleet machine or on credentials** keep asking (`--flota-sin-preguntar` allows them too;
`--sin-permisos` leaves settings untouched). Musubi records which rules it added: reinstalling
replaces them, `quitar` removes them, and your own rules are never touched.

It also sets up **token saving**: the conversation is summarized when it reaches **250k tokens**
(`autoCompactWindow`) instead of growing to nearly a million. Measured over 14 days of real use, 68 %
of the spend was re-reading the whole conversation on every request; summarizing at 250k spends 46 %
less, and it is still more context than a regular Claude session has (200k). Musubi brings the
relevant memory on every turn, after a summary too. `--compactar-en N` picks another
size and `--compactar-en 0` sets none. If you already had your own window, Musubi keeps it.

Prefer to wire a single project? Inside the repo:

```bash
musubi setup        # inject Musubi into the project (workspace + MCP + hooks)
```

`setup` is idempotent: it respects existing `.mcp.json`, skills, `.gitignore` and
`.claude/settings.json`. Don't have the binary yet? See [Installation](#installation).

---

## Installation

The installer lets you **choose the scope**:

- **Local to the repo** — the binary lives in `<repo>/.musubi/bin/`, `.mcp.json` points there and
  **your PATH and machine are untouched**. Delete `.musubi/` and no trace remains. Ideal for trying
  it out without "infecting" your machine.
- **Global** — the binary goes to the user PATH (no admin) and exposes `MUSUBI_BIN`; then you run
  `musubi setup` in any other repo. This is "ecosystem" mode: every project resolves the binary even
  if its path changes.

### Double-click (Windows, no terminal)

Download **`Musubi.exe`** from the [latest release](https://github.com/codeabraham16/musubi/releases)
and **double-click** it. A menu asks `[L]` local or `[G]` global and sets everything up.

### One-liner (interactive: asks local/global)

```powershell
# Windows (PowerShell)
irm -useb https://raw.githubusercontent.com/codeabraham16/musubi/main/scripts/install.ps1 | iex
```

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/codeabraham16/musubi/main/scripts/install.sh | bash
```

Non-interactive (pick the scope via a variable):

```powershell
$env:MUSUBI_SCOPE='global'; irm -useb .../scripts/install.ps1 | iex   # or 'local'
```
```bash
curl -fsSL .../scripts/install.sh | MUSUBI_SCOPE=local bash           # or global
```

Installer variables: `MUSUBI_SCOPE` (local|global), `MUSUBI_DIR` (project folder),
`MUSUBI_NOSETUP=1` (don't run setup), `MUSUBI_BINARY` (use an already-downloaded binary).

> **Private repo:** for the anonymous download to work, releases must be public. If the repo is
> private, install [gh CLI](https://cli.github.com) and authenticate (`gh auth login`) — the
> installer uses it as a fallback.

### From source

```bash
go build -o musubi ./cmd/musubi
```

---

## How it works

`musubi setup` makes the project ready end to end:

- Creates the `.musubi/` workspace (config + database).
- Writes the starter **cognitive skills** into `.musubi/skills/` and the **SDD templates**
  (proposal, spec, design, tasks) into `.musubi/templates/sdd/`.
- Generates/merges `.mcp.json` so the agent **loads the `musubi` server automatically**.
- Injects five **hooks** into `.claude/settings.json` (Claude Code) and protects the DB via `.gitignore`.
  The fifth, `PreCompact`, tells the conversation summary what to keep: the person's rules and
  decisions, the state of the work and the next step.

| Agent | MCP config | Hooks |
|--------|-----------|-------|
| `claude` (default) | `.mcp.json` | SessionStart · UserPromptSubmit · PreToolUse (two matchers: Read, and edits) · Stop · PreCompact |
| `cursor` | `.cursor/mcp.json` | — (Cursor has no hook system) |

```bash
musubi setup --agent cursor
```

### Skill auto-discovery

The first time you open the project, Musubi detects the stack and guides the generation of custom
skills without you writing YAML by hand.

```mermaid
sequenceDiagram
    autonumber
    participant CC as Claude Code
    participant MU as Musubi
    participant CAT as Catalog
    CC->>MU: SessionStart → detect --hook-mode
    alt sentinel absent
        MU-->>CC: JSON instructions (guidance)
        CC->>MU: musubi_detect_stack
        MU-->>CC: ecosystems + frameworks
        CC->>MU: musubi_search_skills
        MU->>CAT: applicability gate (stack·deps·triggers·caps)
        CAT-->>CC: pre-filtered candidates
        CC->>CC: rank by value · drop redundant
        CC->>MU: musubi_save_skill (after confirming with the user)
        MU-->>MU: writes .yaml + sentinel
    else sentinel present
        MU-->>CC: silence (does not re-trigger)
    end
```

The `SessionStart` hook runs `musubi detect --hook-mode`. If the sentinel
`.musubi/skills/.skills-generated` doesn't exist, it emits instructions for the agent to detect the
stack, query the curated catalog (pre-filtered by technical relevance), research the **official**
documentation, **confirm the rules with you** and save each skill with `musubi_save_skill`. From
then on the hook stays silent. To regenerate: delete the sentinel and reopen the project.

---

## Capabilities

### Memory and retrieval

- **Observations** (`musubi_save_observation`) — prose with a `topic_key`; indexed for FTS5 and,
  if embeddings are on, for semantic search.
- **Hybrid retrieval** — `musubi_recall` (token-budgeted), `musubi_search_keyword` (FTS5, always
  available), `musubi_search_semantic` (similarity; requires embeddings).
- **Knowledge graph** — facts as triples (`musubi_save_fact`), per-entity traversal
  (`musubi_recall_facts`) and a graph↔prose bridge (`musubi_entity_context`). Recalling facts costs
  far fewer tokens than recalling prose.
- **Code memory** — save a gist + symbols of a file (`musubi_save_code`) so you **don't re-read it
  whole** later; the `PreToolUse(Read)` hook surfaces it automatically before you read.
- **Automatic maintenance** — near-duplicate consolidation and salience-based forgetting
  (`musubi_maintain`), with database self-healing (`musubi_doctor`).
- **At scale** — semantic search uses an **IVF** vector index that trains itself above a volume
  threshold; below it, exact full-scan.

### Token governor

Musubi **measures and bounds** how much context it injects. The whole core is automatic, local and offline.

```mermaid
flowchart TD
    P["user prompt"] --> T["turn --hook-mode"]
    T --> R["budget-bounded recall"]
    R --> D{"memory new or<br/>changed vs the session?"}
    D -- "delta" --> I["inject only what's new"]
    D -- "nothing new" --> S["silent block"]
    I --> L["holistic per-surface ledger"]
    S --> L
    L --> G{"over the<br/>session budget?"}
    G -- "yes" --> A["proactive alert (1×)"]
    G -- "no" --> C(["agent context"])
    A --> C
```

- **Holistic ledger** — the server accounts for **every** surface it injects (startup priming,
  per-turn recall, pipeline phase, conflicts, code memory and PreToolUse telemetry, hydration,
  skill generation…), not just one. *You can't optimize what you don't measure.*
- **Session budget** — a soft ceiling (`memory.session_token_budget`, default `8000`; `0` disables
  it). `musubi_tokens` reports total, remaining, % used, **status** (`ok` < 75 % · `watch` ≥ 75 % ·
  `over` ≥ 100 %) and the **per-surface breakdown**.
- **Output brevity** *(opt-in)* — `memory.brevity_mode` injects a directive so the agent answers
  **concisely**, trimming **output** tokens (everything else only bounds the **input**). `off`
  (default) does nothing; `lite`/`full`/`ultra` set the level once per session; `auto` only fires
  when spend crosses `session_token_budget` (zero cost below it). It always **preserves exactly**
  code, commands, paths, versions and flags.
- **Differential injection (delta)** — per turn it injects only the memory/phase/conflicts **new or
  changed** relative to the session, instead of repeating everything each turn. Cache-considerate.
- **Content-type estimator** — classifies text (prose / code / JSON) with calibrated divisors;
  optionally tunable with `musubi calibrate` (free, opt-in, see below).

Inspect real spend with the `musubi_tokens` tool (`action: status | reset`).

### Skills: project + marketplace

Two complementary layers:

- **Project skills** (`.musubi/skills/*.yaml`) — local rules the resolver activates based on the
  files in play (triggers + capabilities). Generated during auto-discovery.
- **Curated catalog** (`musubi_search_skills`) — candidates pre-filtered by a **hard applicability
  gate** (stack · deps · triggers · capabilities) from the central catalog.
- **Agent Skills marketplace** (`musubi_discover_skills`) — discovers community `SKILL.md` skills
  (≈1.7 M indexed) **filtered by your stack**. Reads from a harvested static catalog (zero rate
  limit) with a live-API fallback. It's **discovery only**: it returns metadata and the GitHub link
  for you to review and install yourself — Musubi **never** downloads, runs or installs the
  `SKILL.md`.

### Workflow orchestration

Musubi coordinates a **DAG of steps without executing them**: you define the graph, Musubi tells you
what's ready and **remembers progress across sessions** (state in SQLite, resumable).

```yaml
# .musubi/workflows/feature.yaml
id: feature
schema_version: "1.0"
steps:
  - id: explore
  - id: implement
    needs: [explore]
  - id: docs
    needs: [explore]
  - id: verify
    needs: [implement, docs]
```

`musubi_workflow action=start … workflow=feature` → returns the ready steps; you execute and call
`action=complete step=…` → returns the newly-ready ones; and so on until `done`. `action=resume`
picks up a run in another session.

- **Flow control (`when`)** — a step with a model-free condition is skipped if it's false
  (gate / if-then / switch). Operators: `==`, `!=`, `contains`, `and`, `or`, `not`, parentheses;
  references `step.<id>.status` / `step.<id>.result`.
- **Loops (`repeat_while` + `max_iterations`)** — a step is re-offered while the condition holds,
  with a safety cap.

For parallel work, the **multi-agent** blackboard (`musubi_work`) hands out units to sub-agents and
consolidates, and the **phase pipeline** (`musubi_phase`) sequences
explore → plan → code → verify, reminding the agent of the phase each turn.

---

## MCP tools

The server exposes **94 tools**, grouped by domain. There are 99 registered: five are **dormant**
and `tools/list` does not return them, because their context cost was not paid back by their measured
use. They wake up without recompiling via `MUSUBI_TOOLS_ALL=1`, and the list lives next to its reason
in `internal/mcp/tools_dormidas_test.go`:

> `musubi_promote` · `musubi_workflow` · `musubi_resolve_skills` · `musubi_detect_stack` ·
> `musubi_discover_skills`

Until 2026-09-25 there were nine. `musubi_save_fact`, `musubi_log_error`, `musubi_resolve_telemetry`
and `musubi_debate` were woken up because each was the **only** way to do something a Musubi text asks
the agent to do —corroborate a proposed fact, log a failure in VERIFY, resolve a known error, close an
adversarial review—: while dormant, those texts sent the agent down a dead end. Since then no Musubi
text may name a dormant tool; `TestNingunTextoNombraUnaToolDormida` pins it.

Dormant is not retired: a dormant tool is still implemented, tested and **dispatchable by name** — the
only thing it loses is its slot in the catalog, so an agent that never sees it listed will never reach
for it. They are still named below wherever they are needed to explain a flow.

Three of them gate whole sections of this README, and **they are not the same case**. What matters is
not whether the tool answers, but whether the FLOW has another way in:

| Dormant | Is the flow still alive? | How you get in today |
|---|---|---|
| `musubi_promote` | **yes, entirely** | with `team_mode: true` — the default in active repos — `musubi_save_observation` is born `shared` and sync ships it on its own (1,238 of 1,371 notes in this repo). `promote` is left for the rare note that was born local |
| `musubi_discover_skills` | **no, and it wasn't before either** | it was already **opt-in** via `sourcing.marketplace_enabled`, so dormancy is the second lock on a door most installs never opened. The body's Community tab doesn't use it either: it lists the arsenal with `musubi_list_skills` |
| `musubi_workflow` | **the engine yes; your DAG no** | `musubi_sdd` runs the same engine — every `workflow_runs` row in the DB is its own — but with a **fixed** definition: `SDDWorkflowDef` builds the explore→plan→code→verify chain and never reads `.musubi/workflows/`. A graph of your own has no open door today |

The domain table below lists every tool, dormant ones included:

| Domain | Tools |
|---------|--------------|
| **Memory** | `musubi_save_observation` · `musubi_recall` · `musubi_memory_expand` · `musubi_search_keyword` · `musubi_search_semantic` |
| **Design** | `musubi_design` (the design engine as a capability: builds a brief anchored in the `musubi-design` corpus for the caller to compose from; callable from any project, model-free) · `musubi_distill` (OFFLINE distiller: turns `ingested/*` blobs into curated `design-corpus/*` cards; admin, opt-in, idempotent and resumable) · `musubi_sharpen` (OFFLINE sharpener: pairs twin cards by cosine with an LLM judge — MERGE archives the weaker one, KEEP keeps both; admin, opt-in, conservative and reversible: `undo` brings a merged card back) |
| **Knowledge graph** | `musubi_save_fact` · `musubi_recall_facts` · `musubi_entity_context` |
| **Cognition** (3rd pillar) | `musubi_propose_facts` (the LLM PROPOSES into quarantine; the core stays model-free) · `musubi_ask` (reasoned answer over memory, RAG; opt-in) |
| **Write quarantine** | `musubi_propose_observation` (everything an LLM generated lands here, invisible to recall) · `musubi_corroborate` (the way out into recall; keeps the provenance seal) · `musubi_discard_proposal` (the opposite verdict: archives it without making it visible) |
| **Code memory** | `musubi_save_code` · `musubi_recall_code` |
| **Code graph** | `musubi_codegraph_index` · `musubi_codegraph_push` · `musubi_code_graph` · `musubi_impact` · `musubi_map` · `musubi_code_context` · `musubi_detect_changes` |
| **Tokens** | `musubi_tokens` (ledger + session governor) |
| **Skills** | `musubi_detect_stack` · `musubi_search_skills` · `musubi_list_skills` · `musubi_promote_skill` · `musubi_install_skill` · `musubi_save_skill` · `musubi_resolve_skills` · `musubi_skill_usage` (what happened to each skill when it fired) · `musubi_log_skill_decision` · `musubi_discover_skills` (marketplace) · `musubi_author_skill` |
| **Ingestion** | `musubi_ingest_url` (links/media → brain) |
| **Orchestration** | `musubi_workflow` (DAG) · `musubi_work` (multi-agent) · `musubi_phase` (pipeline) · `musubi_sdd` (guided flow) · `musubi_debate` |
| **Hybrid sync** (central brain) | `musubi_promote` · `musubi_sync_status` · `musubi_sync_requeue` · `musubi_sync_pull` · `musubi_sync_pull_ab` (pulls the central's `decididor_ab` rows down into the local base so the decididor's A/B lift materializes cross-machine) |
| **Telemetry & health** | `musubi_log_error` · `musubi_resolve_telemetry` · `musubi_doctor` · `musubi_maintain` · `musubi_insights` · `musubi_tool_usage` (which tools actually get used; persistent ledger) · `musubi_readiness` (how ready the install is, measured by what it DID; an unobserved signal scores zero) |
| **Memory conflicts** | `musubi_conflicts` · `musubi_judge` |
| **Fleet** (device control) | `musubi_fleet_enroll` (**admin**: registers a machine and hands over its token once; the tier decides what can be asked of it) · `musubi_fleet_list` (inventory with `online` DERIVED from the last sign of life, not stored) · `musubi_fleet_metrics` (host telemetry: CPU, RAM, disk, load, uptime; only the machines your credential was granted `metrics` on) · `musubi_fleet_exec` (runs an ARGV on a machine and waits for the result; requires the `exec` capability ON THAT MACHINE) · `musubi_fleet_log` (the audit trail: who ran what, where, and how it went — permanent, while the output expires) · `musubi_fleet_grants` (what each credential can do on each machine —its EFFECTIVE capabilities—; requires `audit` on the machine, the capability to READ audit trails and grants without running anything, and returns no tokens or hashes) · `musubi_fleet_shell` (INTERACTIVE SHELL over SSH; requires the `shell` capability, which is SEPARATE from `exec` and never implied by it: whoever gets a prompt runs anything, so gating it behind `exec` would turn the per-command allowlist into decoration. Two ceilings enforced by the brain: max lifetime and idle) · `musubi_fleet_shell_log` (who had a prompt, where, and for how long; the CONTENT is never recorded) · `musubi_fleet_file_get` (DOWNLOADS a file from a machine's DROP FOLDER —and only from there: the name is a name, never a path—; 100 MB cap. Requires `files:get` on the machine AND on the credential, two locks; SENDING is a separate permission, `files:put`, through `PUT /fleet/files/send`. Follows the same consent rule as the shell) · `musubi_fleet_files` (the file audit trail: what was sent and fetched, by whom, its size and sha256) · `musubi_fleet_screen` (screen session over self-hosted RustDesk: the password is minted per session, short-lived, and **Musubi never stores it**) · `musubi_fleet_sessions` (who asked to view which screen) · `musubi_fleet_cronologia` (WHAT HAPPENED TO a machine within a window: commands, screens and shells CROSSED into a single timeline. The gate is PER FACT, not per list —`exec` for commands, `screen:view` for screens, `shell` for shells—, so two people see two different timelines of the same machine and neither sees more than they should. What the list does NOT contain travels in the response: an empty timeline means «nothing happened OF WHAT I LOOK AT», not «nothing happened») · `musubi_fleet_contexto` (CROSSES what happened to a machine with what the team KNEW: the window's activity alongside the memory notes and the code touched in that same stretch. It is CORRELATION, NOT CAUSE, and every finding carries its `enlace` —`termino` if the text NAMES the machine or one of its services, `ventana` if it merely coincides in time—: merging them would turn any coincidence into a lead. Terms come from the INVENTORY, not from command text, and are declared so you can judge the link) · `musubi_fleet_probe` (goes out to measure what runs no agent: Tier B over SSH, Android over ADB) · `musubi_fleet_services` (what RUNS inside each machine —systemd units, Windows services, containers—; gated by `metrics` on each machine, and `unknown` is NOT `stopped`: a machine that could not enumerate its services is not claiming postgres is down) · `musubi_fleet_service_declare` (**admin**: declares by hand what no machine enumerates on its own —a Tier B, a bot, a bridge—; it inherits the project FROM ITS MACHINE and starts out «declared and not yet measured», a legitimate state. What a person declares is NEVER pruned by the machine's heartbeat —it leaves the inventory when a person removes it—, and re-declaring a decommissioned one brings it back) · `musubi_fleet_consent` (**admin**: what is owed to the person USING the machine when someone asks to come in. A SEPARATE axis from capabilities: `screen` decides who may enter, this decides what happens to whoever is inside. `libre` · `avisa` · `pide` · `prohibido`, and when two sources disagree the MOST RESTRICTIVE wins — a machine hardens what the project said, never loosens it. `pide` on a machine with nobody to ask hardens to `prohibido`, it does not soften to `libre`) · `musubi_fleet_rename` (**admin**: renames a machine KEEPING ITS ID —and with it its audit trail, sessions, services and token—. Renaming is NOT cosmetic: three things index BY NAME and none by id —the grants in `principals.yaml`, the per-command allowlist and policy scope—, so it can silently take `exec` away from someone or hand it over. That is why it does NOT rename on the first call: it reports which credentials and policies name the OLD name AND the NEW one —whose authorization the machine would inherit—, says what to edit, and stops until you pass `confirmar`) · `musubi_fleet_require_approval` (**admin**: turns on FOUR-EYES for a machine — a second principal must approve every `shell` or `screen`. A THIRD axis: capabilities say who may, consent says what is owed to whoever is at the machine, and this says HOW MANY PEOPLE are needed. Off by default, enabled per machine; ⚠ with only one person holding that capability, turning it on is a lock, not a slow control) · `musubi_fleet_approve` (you are the second person: requires THE SAME capability as the requested session — not `admin`: the bar is «you could have done it yourself» — and NOBODY approves their own. Single-use, and a «no» stands until the request expires: if it could be re-asked immediately, the control would be «ask until someone says yes») · `musubi_fleet_approvals` (what is waiting for a second pair of eyes; approval does NOT travel, so you have to come look. Shows only what YOU could approve, and counts what it left out) · `musubi_fleet_revoke` (**admin**: kill switch; the row stays for the audit trail). A device token does **not** authenticate against `/mcp`: it beats against `POST /fleet/heartbeat` and nothing else, so compromising one machine of the fleet does not hand over the team's memory |
| **Identity & access** (central brain) | `musubi_whoami` (who am I? read-only) · `musubi_token_new` · `musubi_token_list` · `musubi_token_revoke` (**admin**: adding/removing members over the network, the counterpart of `musubi token`) |

---

## Configuration

The workspace is configured in `.musubi/config.yaml` (generated by `musubi setup`/`init` with sane
defaults). Main blocks:

```yaml
version: "1.0"
mode: local
skills_auto_resolve: true

embedding:
  provider: none            # none | ollama | openai (-compatible)
  model: nomic-embed-text
  base_url: http://localhost:11434
  dimensions: 768
  api_key_env: OPENAI_API_KEY   # name of the env var; the secret NEVER goes in the yaml

memory:
  recall_token_budget: 400      # default gist budget (bounds selection, not used_tokens)
  gist_max_tokens: 24           # cap of a gist (extractive headline)
  candidate_pool: 50            # candidates to rank before packing
  session_token_budget: 8000    # soft ceiling of the governor (0 = no ceiling)
  brevity_mode: off             # concise-output directive: off|lite|full|ultra|auto
                                #   auto = only when crossing session_token_budget (needs ceiling > 0)

loop:
  per_turn_recall: true         # inject relevant context per turn
  recall_budget: 250
  delta_injection: true         # inject only what's new/changed (cache-considerate)
  surface_conflicts: true
  capture_reminder: true

sourcing:
  enabled: true
  catalog_url: https://raw.githubusercontent.com/codeabraham16/musubi-skills/main/index.json
  marketplace_enabled: false    # opt-in: discovery of external Agent Skills
```

> The curated catalog and the harvested marketplace catalog live in the
> [`musubi-skills`](https://github.com/codeabraham16/musubi-skills) repo; that's why sourcing works
> without you maintaining a local index. Point `catalog_url` at your own repo to curate your own.

Other available blocks (with defaults): `maintenance` (consolidation + forgetting + retention),
`graph`, `conflicts`, `pipeline`, `multiagent`, `vector_index` (IVF index), `startup`, `update`
and `service` (opt-in HTTP transport, loopback only).

---

## CLI reference

```
Installation
  setup [--agent <claude|cursor>]   Inject Musubi into the project (workspace + MCP + hooks)
  init                              Initialize just the .musubi/ workspace (config + DB)

MCP server
  daemon                            MCP server over stdin/stdout (used by the agent)
  serve [--addr host:port]          MCP server over HTTP (opt-in; loopback only)

Memory
  maintain                          Merge near-duplicates and archive cold memories
  doctor                            Diagnose/repair the memory database
  export [--out <path>]             Dump a JSON snapshot (health + tokens + graph) for dashboards
  dashboard [--addr ...] [--no-open] Live local memory UI (read-only · loopback · 0 tokens)
  calibrate [--apply]               (opt-in) Tune the token estimator (requires ANTHROPIC_API_KEY)

Skill catalog
  catalog validate                  Validate a catalog index.json
  catalog merge <url>               Fetch and merge a remote catalog
  catalog harvest                   Harvest a static catalog from the marketplace

Binary
  update                            Download the latest release, verify checksum and self-replace
  version                           Show the binary version
```

`musubi daemon` speaks JSON-RPC 2.0 over stdin/stdout and honors `MUSUBI_HOME` to pin the workspace
(by default, the project directory via `CLAUDE_PROJECT_DIR`).

**To talk to a central brain** — which is what enables the hybrid sync, identity and access, and the
`cerebro` command — two environment variables are required:

| Variable | What it is |
|---|---|
| `MUSUBI_CENTRAL_URL` | the brain's URL (e.g. `http://100.79.126.62:7717`). Without it the channel to the central brain never starts |
| `MUSUBI_TOKEN` | the per-member token issued by `musubi token new`; the writer's `project_id` comes from it |

`musubi provision` sets both and verifies the connection end to end.

---

## Semantic search (embeddings)

Semantic search is **optional**. With `provider: none` (default), `musubi_search_semantic` responds
with an explicit error suggesting keyword search; everything else works.

| Provider | How |
|----------|------|
| `ollama` | Local, no API key. `ollama pull nomic-embed-text` and set `embedding.provider: ollama`. The server calls `POST {base_url}/api/embeddings`. |
| `openai` | The OpenAI API **or any compatible server** (LM Studio, vLLM, LocalAI, Together…). `export OPENAI_API_KEY=…`, adjust `model`/`dimensions` and point `base_url`. |

Agents always pass **text**, never vectors. The API key is read from the env var named in
`api_key_env` and is **never stored in the YAML**.

### `musubi calibrate` — free and optional

The token estimator ships with factory-calibrated divisors. If you want to tune them to your corpus,
`musubi calibrate` measures them against Anthropic's **`count_tokens` endpoint**, which is **not
billed** (it counts tokens, it doesn't generate text). It's opt-in (requires `ANTHROPIC_API_KEY`),
one-time (`--apply` persists the divisors) and the **only** part of Musubi that talks to Anthropic
over the network. **The MCP server never calls the API**: it stays 100 % offline and model-free.

---

## Development

```bash
go build -o musubi ./cmd/musubi   # compile
go test ./...                     # full suite
go test -race ./...               # with the race detector (as in CI)
```

```
cmd/musubi/        # CLI + hooks: setup, init, detect, turn, precheck, daemon, doctor, update…
internal/
  bootstrap/       # injection: MergeMCPServer + MergeClaudeSettings (hooks)
  config/          # config.yaml loading + per-block defaults
  detector/        # DetectStack + ExtractDeps (manifests, mtime cache)
  embedding/       # Provider: Ollama + OpenAI-compatible + Noop
  logx/            # structured logging to stderr
  mcp/             # JSON-RPC 2.0 server + the 94 MCP tools (96 registered − 5 dormant)
  memory/          # SQLite: observations, FTS5, embeddings, graph, IVF index,
                   #   telemetry, code memory, token ledger, workflows
  selfupdate/      # `musubi update`: download + checksum + self-replace
  skills/          # dynamic skill resolver (triggers + capabilities)
  skillsource/     # curated catalog + marketplace (fetch, applicability gate, harvest)
```

Conventions, CI checks and the release flow in [CONTRIBUTING.en.md](CONTRIBUTING.en.md).

---

## Status and roadmap

Mature core covered by tests (`-race` in CI). Already implemented and hardened: hybrid memory,
knowledge graph, code memory, IVF vector index at scale, token governor, skill auto-discovery,
Agent Skills marketplace, DAG workflow engine, multi-agent blackboard and phase pipeline.

Deliberately deferred (with the groundwork already in place):

- **Hot-patch self-correction loop** (telemetry → automatic patch → retry). Today the telemetry
  logging and resolution exist, surfaced proactively before editing a file.
- **Binary code signing** (removing the SmartScreen warning on Windows).

---

## Documentation

- [CHANGELOG.md](CHANGELOG.md) — version history (Keep a Changelog).
- [CONTRIBUTING.en.md](CONTRIBUTING.en.md) — dev setup, CI checks, conventions and release.
- [docs/MCP_SDK_Evaluation.md](docs/MCP_SDK_Evaluation.md) — why the server hand-rolls JSON-RPC.
- [docs/Roadmap_spec-kit_adoption.md](docs/Roadmap_spec-kit_adoption.md) — DAG orchestration, multi-agent and SDD templates.
- [LICENSE](LICENSE) — MIT.
