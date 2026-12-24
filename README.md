<div align="center">

<img src=".github/assets/hero.svg" alt="Musubi (結び): memoria persistente para agentes de IA. Servidor MCP en Go, local-first y model-free." width="100%">

[![Release](https://img.shields.io/github/v/release/codeabraham16/musubi?sort=semver&style=flat-square&labelColor=0C1020&color=6366F1)](https://github.com/codeabraham16/musubi/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/codeabraham16/musubi/ci.yml?branch=main&style=flat-square&labelColor=0C1020&label=CI)](https://github.com/codeabraham16/musubi/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/codeabraham16/musubi?style=flat-square&labelColor=0C1020&color=22D3EE&logo=go&logoColor=white)](go.mod)
[![Licencia: MIT](https://img.shields.io/github/license/codeabraham16/musubi?style=flat-square&labelColor=0C1020&color=98A0C0)](LICENSE)
[![Commits en main desde el último release](https://img.shields.io/github/commits-since/codeabraham16/musubi/latest?style=flat-square&labelColor=0C1020&color=98A0C0)](https://github.com/codeabraham16/musubi/commits/main)

<a href="README.en.md">English</a> · <strong>Español</strong> · <a href="CHANGELOG.md">Changelog</a>

</div>

**Musubi** es un servidor **MCP (Model Context Protocol)** escrito en Go que le da a un agente de IA
una **memoria persistente y eficiente en tokens**. Guarda lo que el proyecto aprende —decisiones,
convenciones, bugs, gists de código—, lo recupera por palabra clave, similitud semántica o grafo de
conocimiento, y le inyecta al agente **solo lo relevante y solo lo nuevo** en cada turno.

Todo corre **local-first**: la memoria vive en una base SQLite dentro de `.musubi/`, sin servicios
externos obligatorios. El núcleo es **model-free**: no hace inferencia ni gasta dinero — la
optimización de tokens, el ranking y la resolución de skills son deterministas y offline.

---

## Novedades

<!-- novedades:inicio -->

**[v0.151.0](https://github.com/codeabraham16/musubi/releases/tag/v0.151.0)** · 24 dic 2026

- Pasar archivos por la flota: mandarle un archivo a una máquina o traerlo, de hasta 100 MB, siempre en una carpeta fija de entrega. Hacen falta dos candados: que la máquina lo admita (`musubi fleet-caps`) y que la persona tenga el permiso (`files:put` o `files:get`). El agente no le cree al cerebro: decide él la carpeta, vuelve a revisar el nombre y la huella, nunca pisa un archivo y no sigue enlaces que apunten afuera.
- Leer la historia de una máquina sin poder operarla: la capacidad `audit` y la herramienta `musubi_fleet_grants`, que dice qué puede cada credencial sobre cada máquina.
- `vive_en` en `principals.yaml`: en qué máquina corre quien usa cada llave, para que el panel muestre de dónde salió cada orden.
- El release trae binario para Linux ARM de 32 bits, así que la Raspberry Pi del fichaje ya se actualiza con `musubi update`.

Y todo lo demás, en el [CHANGELOG](https://github.com/codeabraham16/musubi/blob/v0.151.0/CHANGELOG.md#01510---2026-12-24)

**[v0.150.0](https://github.com/codeabraham16/musubi/releases/tag/v0.150.0)** · 21 dic 2026

- `musubi update` ya no baja de versión: instala un release sólo si es más nuevo que el binario que corre, y `musubi update --help` muestra la ayuda en vez de actualizar. Se suman `--check`, que dice qué haría sin bajar nada, y `--force`.
- Cuando la Sala de Mando trabaja en una PC Windows de la flota, ahora se ve: una tarjeta chica arriba a la derecha, una vez por tanda, y una bolita verde en la bandeja sólo mientras corren comandos.
- Las etiquetas de una máquina de la flota se corrigen con `musubi_fleet_rename`, sin darla de baja ni perder su historia.
- Go 1.26.12 y `golang.org/x/net` v0.64.0: cierran cuatro vulnerabilidades de `net/http` y `x/net` que marcaba `govulncheck`.

Y todo lo demás, en el [CHANGELOG](https://github.com/codeabraham16/musubi/blob/v0.150.0/CHANGELOG.md#01500---2026-12-21)

**[v0.149.0](https://github.com/codeabraham16/musubi/releases/tag/v0.149.0)** · 6 nov 2026

- Musubi deja de OFRECER un catálogo de skills que el agente casi nunca toma —medido: `loaded=0` en 402 turnos— y pasa a EXIGIR la que la tarea necesita. Cuando el reflejo model-free no pinó ninguna skill fuerte, el motor de conciencia —servido desde el cerebro central; el daemon local cae a un no-op— mira el catálogo y, si la tarea exige una, antepone una orden imperativa a la respuesta del recall que ya ocurre («cargá la skill `X` ahora, para esto») en vez de delegar la elección. Nace apagado y detrás de un A/B, porque prender conciencia cuesta: cuatro frenos heredados del juez de rerank acotan el gasto a lo sumo una llamada por recall, y ante motor caído, timeout o cuota agotada degrada best-effort sin romper el recall. Factura la suscripción vía el proxy, nunca en dólares.

Y todo lo demás, en el [CHANGELOG](https://github.com/codeabraham16/musubi/blob/v0.149.0/CHANGELOG.md#01490---2026-11-06)

<!-- novedades:fin -->

---

## Tabla de contenidos

- [Novedades](#novedades)
- [Por qué Musubi](#por-qué-musubi)
- [Arquitectura](#arquitectura)
- [Inicio rápido](#inicio-rápido)
- [Instalación](#instalación)
- [Cómo funciona](#cómo-funciona)
- [Capacidades](#capacidades)
  - [Memoria y recuperación](#memoria-y-recuperación)
  - [Gobernador de tokens](#gobernador-de-tokens)
  - [Skills: proyecto + marketplace](#skills-proyecto--marketplace)
  - [Orquestación de workflows](#orquestación-de-workflows)
- [Herramientas MCP](#herramientas-mcp)
- [Configuración](#configuración)
- [Referencia de CLI](#referencia-de-cli)
- [Búsqueda semántica (embeddings)](#búsqueda-semántica-embeddings)
- [Desarrollo](#desarrollo)
- [Estado y roadmap](#estado-y-roadmap)
- [Documentación](#documentación)

---

## Por qué Musubi

| Capacidad | Qué hace |
|---|---|
| **Memoria persistente** | Observaciones, hechos (grafo) y gists de código que sobreviven entre sesiones, en SQLite local. |
| **Recuperación híbrida** | Texto completo (FTS5), similitud semántica (índice vectorial IVF a escala) y recorrido de grafo — combinables. |
| **Eficiente en tokens** | Gobernador de sesión: mide **todas** las superficies que inyecta, las acota por presupuesto e inyecta por **delta** (solo lo nuevo). Model-free. |
| **Skills automáticas** | Detecta el stack y genera skills del proyecto; descubre Agent Skills de la comunidad filtradas por tu stack. |
| **Orquestación model-free** | Motor de workflows DAG resumible (condiciones, loops) y pizarra multi-agente — Musubi secuencia, el agente ejecuta. |
| **Local-first & privado** | Sin servicios externos obligatorios. Embeddings opcionales (Ollama local u OpenAI-compatible). El secreto nunca toca el YAML. |
| **Cero fricción** | Un comando (`musubi agente instalar`) deja a Musubi activo en todos tus proyectos; `musubi setup` cablea uno solo. Idempotentes. |

---

## Arquitectura

```mermaid
flowchart LR
    subgraph CC["Claude Code"]
        direction TB
        H1["SessionStart"]
        H2["UserPromptSubmit"]
        H3["PreToolUse<br/>(Read · edición)"]
        H4["PreCompact"]
        H5["Stop"]
    end
    subgraph M["Musubi · daemon Go"]
        direction TB
        RPC["JSON-RPC 2.0 / stdio<br/>94 herramientas MCP"]
        COG["resolver de skills · grafo<br/>gobernador de tokens<br/>conflictos · workflows"]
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

Cinco hooks alimentan al daemon; el daemon habla MCP y persiste todo en SQLite. Lo que vuelve al
agente (gist de código, contexto por turno) se **mide** y se inyecta como **delta** — solo lo nuevo
respecto del turno anterior.

---

## Inicio rápido

```bash
musubi agente instalar   # una vez por máquina: Musubi activo en TODOS los proyectos
```

Instala Musubi como plugin de Claude Code (`~/.claude/skills/musubi/`). Desde la próxima sesión,
en cualquier repo git el agente tiene la memoria, sus herramientas y las skills de Musubi, sin
configurar nada por proyecto: la memoria se crea sola en la raíz del repo, con su propio
`.gitignore` para no ensuciar el `git status`. Fuera de un repo —el home, una carpeta suelta—
Musubi queda inerte y no crea nada. Donde un repo ya tiene su propio cableado (`musubi setup`), el
plugin se hace a un lado y ese repo sigue como estaba. `musubi agente estado` dice si el plugin
está al día con el binario; `musubi agente quitar` lo saca.

La instalación también deja los **permisos** de Claude Code en `~/.claude/settings.json`, para que
el agente use Musubi sin pedirte confirmación en cada llamada: los servidores de Musubi quedan
permitidos, y las tools que actúan **sobre otra máquina de la flota o sobre credenciales** siguen
preguntando (`--flota-sin-preguntar` también las permite; `--sin-permisos` no toca nada). Musubi
anota qué reglas agregó: reinstalar las reemplaza, `quitar` las saca, y las tuyas no se tocan nunca.

Y deja el **ahorro de tokens**: la conversación se resume al llegar a **250k tokens**
(`autoCompactWindow`) en vez de crecer hasta cerca del millón. Medido sobre 14 días de uso real, el
68 % del gasto era releer la conversación entera en cada pedido; resumir a los 250k gasta un 46 %
menos, y sigue siendo más contexto que el de una sesión normal de Claude (200k). Musubi trae la
memoria relevante en cada turno, también después de un resumen. `--compactar-en N` elige otro
tamaño y `--compactar-en 0` no pone ninguno. Si ya tenías una ventana tuya, Musubi la respeta.

¿Preferís cablear un solo proyecto? Adentro del repo:

```bash
musubi setup        # inyecta Musubi en el proyecto (workspace + MCP + hooks)
```

`setup` es idempotente: respeta `.mcp.json`, skills, `.gitignore` y `.claude/settings.json`
existentes. ¿Todavía no tenés el binario? Ver [Instalación](#instalación).

---

## Instalación

El instalador te deja **elegir el alcance**:

- **Local al repo** — el binario queda en `<repo>/.musubi/bin/`, el `.mcp.json` apunta ahí y
  **no se toca el PATH ni la PC**. Borrás `.musubi/` y no queda rastro. Ideal para probar sin
  "infectar" la máquina.
- **Global** — el binario va al PATH del usuario (sin admin) y se expone `MUSUBI_BIN`; después
  usás `musubi setup` en cualquier otro repo. Es el modo "ecosistema": todos los proyectos
  resuelven el binario aunque cambie la ruta.

### Doble clic (Windows, sin terminal)

Descargá **`Musubi.exe`** de la [última release](https://github.com/codeabraham16/musubi/releases)
y hacé **doble clic**. Un menú te pregunta `[L]` local o `[G]` global y deja todo listo.

### Una línea (interactivo: pregunta local/global)

```powershell
# Windows (PowerShell)
irm -useb https://raw.githubusercontent.com/codeabraham16/musubi/main/scripts/install.ps1 | iex
```

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/codeabraham16/musubi/main/scripts/install.sh | bash
```

No interactivo (elegís el alcance por variable):

```powershell
$env:MUSUBI_SCOPE='global'; irm -useb .../scripts/install.ps1 | iex   # o 'local'
```
```bash
curl -fsSL .../scripts/install.sh | MUSUBI_SCOPE=local bash           # o global
```

Variables del instalador: `MUSUBI_SCOPE` (local|global), `MUSUBI_DIR` (carpeta del proyecto),
`MUSUBI_NOSETUP=1` (no correr setup), `MUSUBI_BINARY` (usar un binario ya descargado).

> **Repo privado:** para que la descarga anónima funcione, las releases deben ser públicas. Si el
> repo es privado, instalá [gh CLI](https://cli.github.com) y autenticate (`gh auth login`) — el
> instalador lo usa como fallback.

### Desde fuente

```bash
go build -o musubi ./cmd/musubi
```

> ⚠️ Ese binario sale **capado** respecto del que se publica en las releases: sin el build tag
> `treesitter`, los lenguajes que no son Go quedan en solo-símbolos y el grafo de código no deriva
> nada (`internal/codeintel/treesit_off.go`). Para el equivalente al de release:
>
> ```bash
> go build -tags 'treesitter grammar_subset grammar_subset_typescript grammar_subset_tsx grammar_subset_javascript grammar_subset_python' -o musubi ./cmd/musubi
> ```

---

## Cómo funciona

`musubi setup` deja el proyecto listo de punta a punta:

- Crea el workspace `.musubi/` (config + base de datos).
- Escribe las **skills cognitivas** de arranque en `.musubi/skills/` y los **templates SDD**
  (proposal, spec, design, tasks) en `.musubi/templates/sdd/`.
- Genera/mergea `.mcp.json` para que el agente **cargue el servidor `musubi` automáticamente**.
- Inyecta cinco **hooks** en `.claude/settings.json` (Claude Code) y protege la base en `.gitignore`. El
  quinto, `PreCompact`, le dice al resumen de la conversación qué conservar: las reglas y decisiones de
  la persona, el estado del trabajo y el próximo paso.

| Agente | Config MCP | Hooks |
|--------|-----------|-------|
| `claude` (default) | `.mcp.json` | SessionStart · UserPromptSubmit · PreToolUse (dos matchers: Read, y edición) · Stop · PreCompact |
| `cursor` | `.cursor/mcp.json` | — (Cursor no tiene sistema de hooks) |

```bash
musubi setup --agent cursor
```

### Auto-descubrimiento de skills

Al abrir el proyecto por primera vez, Musubi detecta el stack y guía la generación de skills
personalizadas sin que escribas YAML a mano.

```mermaid
sequenceDiagram
    autonumber
    participant CC as Claude Code
    participant MU as Musubi
    participant CAT as Catálogo
    CC->>MU: SessionStart → detect --hook-mode
    alt sentinel ausente
        MU-->>CC: instrucciones JSON (guía)
        CC->>MU: musubi_detect_stack
        MU-->>CC: ecosistemas + frameworks
        CC->>MU: musubi_search_skills
        MU->>CAT: gate de aplicabilidad (stack·deps·triggers·caps)
        CAT-->>CC: candidatas pre-filtradas
        CC->>CC: rankea por valor · descarta redundantes
        CC->>MU: musubi_save_skill (tras confirmar con el usuario)
        MU-->>MU: escribe .yaml + sentinel
    else sentinel presente
        MU-->>CC: silencio (no re-dispara)
    end
```

El hook `SessionStart` corre `musubi detect --hook-mode`. Si el sentinel
`.musubi/skills/.skills-generated` no existe, emite instrucciones para que el agente detecte el
stack, consulte el catálogo curado (pre-filtrado por relevancia técnica), investigue la
documentación **oficial**, **confirme las reglas con vos** y guarde cada skill con
`musubi_save_skill`. A partir de ahí el hook queda en silencio. Para regenerar: borrar el sentinel
y reabrir el proyecto.

---

## Capacidades

### Memoria y recuperación

- **Observaciones** (`musubi_save_observation`) — prosa con `topic_key`; se indexan para FTS5 y,
  si hay embeddings, para búsqueda semántica.
- **Recuperación híbrida** — `musubi_recall` (por presupuesto de tokens), `musubi_search_keyword`
  (FTS5, siempre disponible), `musubi_search_semantic` (similitud; requiere embeddings).
- **Grafo de conocimiento** — hechos como tripletas (`musubi_save_fact`), recorrido por entidad
  (`musubi_recall_facts`) y puente grafo↔prosa (`musubi_entity_context`). Recuperar hechos cuesta
  muchísimos menos tokens que recuperar prosa.
- **Memoria de código** — guardá un gist + símbolos de un archivo (`musubi_save_code`) para **no
  re-leerlo entero** después; el hook `PreToolUse(Read)` lo surface automáticamente antes de leer.
- **Mantenimiento automático** — consolidación de casi-duplicados y olvido por saliencia
  (`musubi_maintain`), con auto-curación de la base (`musubi_doctor`).
- **A escala** — la búsqueda semántica usa un índice vectorial **IVF** que se entrena solo por
  encima de un umbral de volumen; debajo, full-scan exacto.

### Gobernador de tokens

Musubi **mide y acota** cuánto contexto inyecta. Todo el núcleo es automático, local y offline.

```mermaid
flowchart TD
    P["prompt del usuario"] --> T["turn --hook-mode"]
    T --> R["recall por presupuesto"]
    R --> D{"¿memoria nueva o<br/>modificada vs la sesión?"}
    D -- "delta" --> I["inyecta solo lo nuevo"]
    D -- "nada nuevo" --> S["bloque silencioso"]
    I --> L["ledger holístico por superficie"]
    S --> L
    L --> G{"¿supera el<br/>presupuesto de sesión?"}
    G -- "sí" --> A["alerta proactiva (1×)"]
    G -- "no" --> C(["contexto del agente"])
    A --> C
```

- **Ledger holístico** — el server contabiliza **todas** las superficies que inyecta (priming de
  arranque, recall por turno, fase del pipeline, conflictos, memoria de código y telemetría del
  PreToolUse, hidratación, generación de skills…), no solo una. *No podés optimizar lo que no medís.*
- **Presupuesto de sesión** — un techo blando (`memory.session_token_budget`, default `8000`;
  `0` lo desactiva). `musubi_tokens` reporta total, restante, % usado, **estado**
  (`ok` < 75 % · `watch` ≥ 75 % · `over` ≥ 100 %) y el **desglose por superficie**.
- **Brevedad de salida** *(opt-in)* — `memory.brevity_mode` inyecta una directiva para que el agente
  responda **conciso**, recortando los tokens de **salida** (lo demás solo acota la **entrada**).
  `off` (default) no hace nada; `lite`/`full`/`ultra` fijan el nivel una vez por sesión; `auto` solo
  dispara cuando el gasto cruza `session_token_budget` (costo cero por debajo). Siempre **preserva exacto**
  código, comandos, rutas, versiones y flags.
- **Inyección diferencial (delta)** — por turno se inyecta solo la memoria/fase/conflictos **nuevos
  o modificados** respecto de la sesión, en vez de repetir todo cada turno. Cache-considerate.
- **Estimador por tipo de contenido** — clasifica el texto (prosa / código / JSON) con divisores
  calibrados; opcionalmente afinables con `musubi calibrate` (gratis, opt-in, ver abajo).

Inspeccioná el gasto real con la herramienta `musubi_tokens` (`action: status | reset`).

### Skills: proyecto + marketplace

Dos capas complementarias:

- **Skills del proyecto** (`.musubi/skills/*.yaml`) — reglas locales que el resolver activa según
  los archivos en juego (triggers + capabilities). Se generan en el auto-descubrimiento.
- **Catálogo curado** (`musubi_search_skills`) — candidatas pre-filtradas por un **gate de
  aplicabilidad duro** (stack · deps · triggers · capabilities) desde el catálogo central.
- **Marketplace de Agent Skills** (`musubi_discover_skills`) — descubre skills `SKILL.md` de la
  comunidad (≈1.7 M indexadas) **filtradas por tu stack**. Lee de un catálogo estático cosechado
  (cero rate limit) con fallback a la API en vivo. Es **solo de descubrimiento**: devuelve metadatos
  y el enlace de GitHub para que los revises e instales por tu cuenta — Musubi **nunca** baja,
  ejecuta ni instala el `SKILL.md`. **Doble candado hoy:** es opt-in (`sourcing.marketplace_enabled`)
  *y* la tool está dormida, así que además pide `MUSUBI_TOOLS_ALL=1`.

### Orquestación de workflows

Son **dos capas** y conviene no confundirlas: **SDD** es el flujo que se usa todos los días, y el
**motor DAG** es la maquinaria de abajo — que además acepta un grafo propio, hoy detrás de una
variable de entorno.

#### SDD — el flujo guiado (`musubi_sdd`)

Es la puerta viva: **todos los `workflow_runs` de la base salen de acá.** No se escribe YAML — a
partir del nombre de un cambio, Musubi arma la cadena canónica y te guía fase por fase:

`proposal` → `spec` → `design` → `tasks` → `implement` → `verify` → `archive`

Las cuatro primeras son documentales y traen plantilla en `.musubi/templates/sdd/<fase>.md`; las tres
últimas son acción, no documento.

**Lo que lo separa de un checklist es la fusión memoria ↔ orquestación.** Al cerrar una fase con
`action=complete` se persiste su **contrato de resultado** —`summary`, `artifacts`, `risks`,
`next_recommended`— como una observación bajo `sdd/<cambio>/<fase>`. Las fases siguientes recuperan
esos artefactos **por referencia** con `musubi_recall` (~300 tokens) en vez de releer los archivos
(3.000–15.000 tokens). Musubi secuencia y recuerda; el agente ejecuta.

El `run_id` es determinista (`sdd-<slug-del-cambio>`), así que el flujo es **resumible entre
sesiones** y no hay dos runs para el mismo cambio.

```text
action=start    change=…                    → arranca y devuelve la fase activa
action=complete change=… phase=… summary=…  → cierra la fase y devuelve la siguiente
action=next | action=status  change=…       → reconsulta sin cerrar nada
```

#### El motor DAG por debajo (`musubi_workflow`)

Coordina un **DAG de pasos sin ejecutarlos**: vos definís el grafo, Musubi te dice qué está listo y
**recuerda el progreso entre sesiones** (estado en SQLite, resumible). SDD es un caso particular de
esto: una cadena lineal que Musubi genera por vos.

> ⚠️ **Esta capa está cerrada por defecto.** El motor corre —es el que ejecuta SDD—, pero la tool que
> acepta *tu* grafo está entre las cinco dormidas: para el yaml de acá abajo hace falta
> `MUSUBI_TOOLS_ALL=1`. Sin esa variable, lo único que corre es la cadena fija de SDD.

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

`musubi_workflow action=start … workflow=feature` → devuelve los steps listos; ejecutás y hacés
`action=complete step=…` → devuelve los nuevos listos; y así hasta `done`. `action=resume` retoma
un run en otra sesión.

- **Control de flujo (`when`)** — un step con una condición model-free se salta si es falsa
  (gate / if-then / switch). Operadores: `==`, `!=`, `contains`, `and`, `or`, `not`, paréntesis;
  referencias `step.<id>.status` / `step.<id>.result`.
- **Loops (`repeat_while` + `max_iterations`)** — un step se re-ofrece mientras la condición sea
  verdadera, con cota de seguridad.

Para trabajo paralelo, la pizarra **multi-agente** (`musubi_work`) reparte unidades entre
sub-agentes y consolida, y el **pipeline por fases** (`musubi_phase`) secuencia
explorar → planear → codear → verificar recordándole la fase al agente cada turno.

---

## Herramientas MCP

El servidor expone **94 herramientas**, agrupadas por dominio. Hay 99 registradas: cinco están
**dormidas** y `tools/list` no las devuelve, porque su costo en contexto no se pagaba con su uso
medido. Se despiertan sin recompilar con `MUSUBI_TOOLS_ALL=1`, y la lista vive con su motivo al lado
en `internal/mcp/tools_dormidas_test.go`:

> `musubi_promote` · `musubi_workflow` · `musubi_resolve_skills` · `musubi_detect_stack` ·
> `musubi_discover_skills`

Hasta el 2026-09-25 eran nueve. `musubi_save_fact`, `musubi_log_error`, `musubi_resolve_telemetry` y
`musubi_debate` se despertaron porque cada una era la **única** forma de hacer algo que un texto de
Musubi le pide al agente —corroborar un hecho propuesto, registrar un fallo en VERIFY, resolver un
error conocido, cerrar una revisión adversaria—: dormidas, esos textos lo mandaban a un callejón.
Desde entonces ningún texto de Musubi puede nombrar una dormida; lo fija
`TestNingunTextoNombraUnaToolDormida`.

Abajo se nombran igual donde hacen falta para explicar un flujo: **si una de esas cinco aparece en la
tabla, hoy no se puede invocar sin esa variable.**

Tres de ellas son la puerta de secciones enteras de este README, y **no son el mismo caso**. Lo que
importa no es si la tool responde, sino si el FLUJO tiene otra entrada:

| Dormida | ¿El flujo sigue vivo? | Por dónde entra hoy |
|---|---|---|
| `musubi_promote` | **sí, entero** | con `team_mode: true` —el default de los repos activos— `musubi_save_observation` ya nace `shared` y el sync la despacha sola (1.238 de 1.371 notas en este repo). `promote` quedó para el caso raro de una nota que nació local |
| `musubi_discover_skills` | **no, y tampoco antes** | ya era **opt-in** por `sourcing.marketplace_enabled`, así que la dormancia es el segundo candado de una puerta que la mayoría de las instalaciones nunca abrió. La solapa Comunidad del cuerpo tampoco la usa: lista el arsenal con `musubi_list_skills` |
| `musubi_workflow` | **el motor sí; tu DAG no** | `musubi_sdd` corre el mismo motor —los `workflow_runs` de la base son todos suyos— pero con una definición **fija**: `SDDWorkflowDef` arma la cadena explorar→planear→codear→verificar y nunca lee `.musubi/workflows/`. Un grafo propio no tiene hoy ninguna puerta abierta |


| Dominio | Herramientas |
|---------|--------------|
| **Memoria** | `musubi_save_observation` · `musubi_recall` · `musubi_memory_expand` · `musubi_search_keyword` · `musubi_search_semantic` · `musubi_brain_graph` |
| **Diseño** | `musubi_design` (el motor de diseño como capacidad: arma un brief anclado en el acervo `musubi-design` para que el caller componga; invocable desde cualquier proyecto, model-free) · `musubi_distill` (destilador OFFLINE del acervo: convierte los blobs `ingested/*` en tarjetas curadas `design-corpus/*`; admin, opt-in, idempotente y reanudable) · `musubi_sharpen` (afilador OFFLINE: junta las tarjetas gemelas por coseno con un juez LLM — MERGE archiva la más débil, KEEP las conserva; admin, opt-in, conservador y reversible: `undo` devuelve una tarjeta fusionada) |
| **Grafo de conocimiento** | `musubi_save_fact` · `musubi_recall_facts` · `musubi_entity_context` |
| **Cognición** (3er pilar) | `musubi_propose_facts` (el LLM PROPONE en cuarentena; el core sigue model-free) · `musubi_ask` (respuesta razonada sobre la memoria, RAG; opt-in) |
| **Cuarentena de escritura** | `musubi_propose_observation` (todo lo que generó un LLM entra acá, invisible al recall) · `musubi_corroborate` (la salida hacia el recall; conserva el sello de procedencia) · `musubi_discard_proposal` (el veredicto opuesto: la archiva sin volverla visible) |
| **Memoria de código** | `musubi_save_code` · `musubi_recall_code` |
| **Grafo de código** | `musubi_codegraph_index` · `musubi_codegraph_push` · `musubi_code_graph` · `musubi_code_graph_viz` · `musubi_impact` · `musubi_map` · `musubi_code_context` · `musubi_detect_changes` |
| **Tokens** | `musubi_tokens` (ledger + gobernador de sesión) |
| **Skills** | `musubi_detect_stack` · `musubi_search_skills` · `musubi_list_skills` · `musubi_promote_skill` · `musubi_install_skill` · `musubi_save_skill` · `musubi_resolve_skills` · `musubi_skill_usage` (qué pasó con cada skill al activarse) · `musubi_log_skill_decision` · `musubi_discover_skills` (marketplace) · `musubi_author_skill` |
| **Ingesta** | `musubi_ingest_url` (links/media → cerebro) |
| **Orquestación** | `musubi_workflow` (DAG) · `musubi_work` (multi-agente) · `musubi_phase` (pipeline) · `musubi_sdd` (flujo guiado) · `musubi_debate` |
| **Sync híbrido** (cerebro central) | `musubi_promote` · `musubi_sync_status` · `musubi_sync_requeue` · `musubi_sync_pull` · `musubi_sync_pull_ab` (baja las filas `decididor_ab` del central a la base local para que el lift A/B del decididor se materialice cross-machine) |
| **Telemetría y salud** | `musubi_log_error` · `musubi_resolve_telemetry` · `musubi_doctor` · `musubi_maintain` · `musubi_insights` · `musubi_tool_usage` (qué herramientas se usan de verdad; ledger persistente) · `musubi_readiness` (qué tan lista está la instalación, medido por lo que HIZO; una señal no observada puntúa cero) |
| **Conflictos de memoria** | `musubi_conflicts` · `musubi_judge` |
| **Flota** (control de dispositivos) | `musubi_fleet_enroll` (**admin**: da de alta una máquina y entrega su token una sola vez; el tier decide qué se le puede pedir) · `musubi_fleet_list` (inventario con `online` DERIVADO de la última señal de vida, no guardado) · `musubi_fleet_metrics` (telemetría del host: CPU, RAM, disco, carga, uptime; sólo las máquinas donde tu credencial tiene concedida `metrics`) · `musubi_fleet_exec` (ejecuta un ARGV en una máquina y espera el resultado; exige la capacidad `exec` sobre ESA máquina) · `musubi_fleet_log` (la bitácora: quién ejecutó qué, dónde y cómo salió — permanente, mientras la salida caduca) · `musubi_fleet_grants` (qué puede cada credencial sobre cada máquina —sus capacidades EFECTIVAS—; exige `audit` sobre la máquina, la capacidad de LEER bitácoras y concesiones sin poder ejecutar nada, y no devuelve tokens ni hashes) · `musubi_fleet_shell` (SHELL INTERACTIVA sobre SSH; exige la capacidad `shell`, que es APARTE de `exec` y no se deriva de ella: quien obtiene un prompt corre lo que quiera, así que gatearla con `exec` volvería decoración la allowlist de comandos. Dos techos que aplica el cerebro: vida máxima e inactividad) · `musubi_fleet_shell_log` (quién tuvo un prompt, dónde y por cuánto; el CONTENIDO no se graba) · `musubi_fleet_file_get` (BAJA un archivo de la CARPETA DE ENTREGA de una máquina —y sólo de ahí: el nombre es un nombre, nunca una ruta—; tope 100 MB. Exige `files:get` en la máquina Y en la credencial, dos candados; MANDAR es otro permiso, `files:put`, y va por `PUT /fleet/files/send`. Sigue la misma regla de consentimiento que la shell) · `musubi_fleet_files` (la bitácora de archivos: qué se mandó y qué se bajó, quién, cuánto pesa y su sha256) · `musubi_fleet_screen` (sesión de pantalla sobre RustDesk self-hosted: la contraseña se acuña por sesión, dura poco y **Musubi no la guarda**) · `musubi_fleet_sessions` (quién pidió mirar qué pantalla) · `musubi_fleet_cronologia` (QUÉ LE PASÓ a una máquina en una ventana: comandos, pantallas y shells CRUZADOS en una sola línea de tiempo. La compuerta es POR HECHO y no por la lista —`exec` los comandos, `screen:view` las pantallas, `shell` las shells—, así que dos personas ven dos cronologías distintas de la misma máquina y ninguna ve de más. Lo que la lista NO contiene viaja en la respuesta: una cronología vacía significa «no pasó nada DE LO QUE YO MIRO», no «no pasó nada») · `musubi_fleet_contexto` (CRUZA lo que le pasó a una máquina con lo que el equipo SABÍA: la actividad de la ventana junto a las notas de la memoria y el código tocado en ese mismo rato. Es CORRELACIÓN, NO CAUSA, y cada hallazgo trae su `enlace` —`termino` si el texto NOMBRA la máquina o uno de sus servicios, `ventana` si sólo coincide en el tiempo—: mezclarlos convertiría cualquier coincidencia en una pista. Los términos salen del INVENTARIO, no del texto de los comandos, y se declaran para que puedas juzgar el enlace) · `musubi_fleet_probe` (sale a medir lo que no corre un agente: Tier B por SSH, Android por ADB) · `musubi_fleet_services` (qué CORRE adentro de cada máquina —units, servicios de Windows, contenedores—; se gatea con `metrics` sobre cada máquina, y `desconocido` NO es `detenido`: una máquina que no pudo enumerar sus servicios no está diciendo que el postgres esté caído) · `musubi_fleet_service_declare` (**admin**: declara a mano lo que ninguna máquina enumera sola —un Tier B, un bot, un puente—; hereda el proyecto DE SU MÁQUINA y nace «declarado y todavía sin medir», que es un estado legítimo. Lo declarado a mano NO lo poda el latido de la máquina —sale del inventario cuando lo saca una persona—, y volver a declarar uno dado de baja lo reactiva) · `musubi_fleet_consent` (**admin**: qué se le debe a la persona que está USANDO la máquina cuando alguien pide entrar. Es un eje SEPARADO de las capacidades: `screen` decide quién puede entrar, esto decide qué pasa con quien está adentro. `libre` · `avisa` · `pide` · `prohibido`, y cuando dos fuentes discrepan gana la MÁS RESTRICTIVA — una máquina endurece lo que el proyecto dijo, nunca lo afloja. `pide` sobre una máquina sin nadie a quien preguntarle se endurece a `prohibido` y no se afloja a `libre`) · `musubi_fleet_rename` (**admin**: le cambia el NOMBRE a una máquina CONSERVANDO SU ID —y con él su bitácora, sus sesiones, sus servicios y su token—. Renombrar NO es cosmético: tres cosas indexan por NOMBRE y ninguna por id —las concesiones de `principals.yaml`, la allowlist por comando y el alcance de las políticas—, así que puede sacarle `exec` a alguien o dárselo en silencio. Por eso NO renombra en el primer llamado: informa qué credenciales y políticas nombran el nombre viejo Y el nuevo —cuya autorización la máquina heredaría—, dice qué editar, y se planta hasta que le pases `confirmar`) · `musubi_fleet_require_approval` (**admin**: enciende CUATRO OJOS sobre una máquina — que un segundo principal apruebe cada `shell` o `screen`. Es un TERCER eje: las capacidades dicen quién puede, el consentimiento qué se le debe a quien está en la máquina, y esto CUÁNTAS PERSONAS hacen falta. Viene apagado y se enciende máquina por máquina; ⚠ con una sola persona con esa capacidad, encenderlo es un candado, no un control lento) · `musubi_fleet_approve` (sos la segunda persona: exige LA MISMA capacidad que la sesión pedida —no `admin`: la barra es «podrías haberlo hecho vos»— y NADIE aprueba la suya. De un solo uso, y un «no» vale hasta que la solicitud vence: si se pudiera volver a pedir en el acto, el control sería «pedir hasta que alguien diga que sí») · `musubi_fleet_approvals` (qué está esperando un segundo par de ojos; la aprobación NO VIAJA, así que hay que venir a mirarla. Sólo muestra lo que VOS podrías aprobar, y cuenta aparte lo que dejó afuera) · `musubi_fleet_revoke` (**admin**: kill-switch; la fila queda para la auditoría) · `musubi_fleet_rotate` (**admin**: rota el token de una máquina SIN tocarla ni re-enrolarla; los DOS tokens valen hasta que el agente late con el nuevo, así que rotar cuarenta máquinas deja de exigir ir a cada una) · `musubi_fleet_maintenance` (declara una VENTANA de mantenimiento: «de acá a tantos minutos, ésta va a estar rara a propósito». No sólo calla las alertas — eso lo hace un `silence` cualquiera— sino que además lo deja escrito como intención, para que después se sepa que la rareza estaba planeada). El token de un dispositivo **no** autentica en `/mcp`: late contra `POST /fleet/heartbeat` y nada más, para que comprometer una máquina de la flota no entregue la memoria del equipo |
| **Identidad y acceso** (cerebro central) | `musubi_whoami` (¿quién soy? read-only) · `musubi_token_new` · `musubi_token_list` · `musubi_token_revoke` (**admin**: alta/baja de miembros por la red, la contracara de `musubi token`) |

> Los tres pilares de Musubi: **Memoria** (ledger durable + grafo bi-temporal + recall model-free),
> **Orquestación** (SDD + DAG + pizarra multi-agente) y **Cognición** (el LLM propone, nunca escribe
> directo; el núcleo permanece model-free y determinista).

---

## Configuración

El workspace se configura en `.musubi/config.yaml` (lo genera `musubi setup`/`init` con defaults
sensatos). Bloques principales:

```yaml
version: "1.0"
mode: local
skills_auto_resolve: true

embedding:
  provider: none            # none | ollama | openai (-compatible)
  model: nomic-embed-text
  base_url: http://localhost:11434
  dimensions: 768
  api_key_env: OPENAI_API_KEY   # nombre de la env var; el secreto NUNCA va en el yaml

memory:
  recall_token_budget: 400      # presupuesto de gists por defecto (acota la selección, no used_tokens)
  gist_max_tokens: 24           # tope de un gist (titular extractivo)
  candidate_pool: 50            # candidatos a rankear antes de empaquetar
  session_token_budget: 8000    # techo blando del gobernador (0 = sin techo)
  brevity_mode: off             # directiva de salida concisa: off|lite|full|ultra|auto
                                #   auto = solo al cruzar session_token_budget (requiere techo > 0)

loop:
  per_turn_recall: true         # inyectar contexto relevante por turno
  recall_budget: 250
  delta_injection: true         # inyectar solo lo nuevo/modificado (cache-considerate)
  surface_conflicts: true
  capture_reminder: true

sourcing:
  enabled: true
  catalog_url: https://raw.githubusercontent.com/codeabraham16/musubi-skills/main/index.json
  marketplace_enabled: false    # opt-in: descubrimiento de Agent Skills externas

cognition:                      # 3er pilar: OPT-IN. Sin provider, el cerebro es 100% model-free
  provider: openai-compat       # "" | none | openai-compat
  model: claude-sonnet-4-5      # se estampa como PROCEDENCIA de lo que el motor produzca
  endpoint: http://127.0.0.1:4000/v1
  auth_token_env: MUSUBI_COGNITION_TOKEN
  gateway:
    mode: scrub                 # portero de privacidad: scrub (default) | refuse | off
```

### El portero de privacidad

**Ningún secreto detectable sale de Musubi sin taparse.** Hay dos superficies por las que el texto
puede irse a un servicio externo, y cada una tiene su portero:

| Superficie | Config | Qué sale por ahí |
|---|---|---|
| Motor de cognición (LLM) | `cognition.gateway.mode` | prompts de `musubi_ask` y del juez del recall |
| Proveedor de embeddings | `embedding.gateway.mode` | lo que se guarda **y las consultas** |

Los dos porteros se instalan dentro del **único constructor** de su pilar, así que todo proveedor
—el de hoy y el que se agregue mañana— nace protegido; no existe una versión sin él que alguien
pueda tomar por error. Los que no abren un socket (`none`, `static`) no se envuelven: sin frontera
no hay nada que cuidar, y ese camino queda bit-idéntico.

En `scrub` (el default) cada secreto se reemplaza antes de salir. Del lado de la cognición el
marcador es **reversible**, y se repone al volver:

```
entrada:   "usá la clave sk-ant-api03-REAL para autenticar"
al motor:  "usá la clave [[MSB:ai-provider-key:1]] para autenticar"
respuesta: "poné [[MSB:ai-provider-key:1]] en el header"
al caller: "poné sk-ant-api03-REAL en el header"
```

El modelo razona igual. Nunca vio el valor. `Restore` sólo repone marcadores que *esa* llamada
acuñó, así que un motor malicioso no puede inventar un marcador para hacer aparecer un secreto que
nunca recibió.

Del lado de los **embeddings** no hace falta vuelta: lo que devuelven es un vector, no texto. Ahí el
secreto se reemplaza por `[REDACTED:<tipo>]` y se embebe el texto tapado — que es exactamente el
vector que uno quiere guardar. Como el portero está en el constructor, el texto que se **indexa** y
el que se **consulta** pasan por la misma transformación, así que tapar no degrada la búsqueda.

| Modo | Cuándo |
|---|---|
| `scrub` | **Default.** Tapa antes de salir (y repone, en la cognición) |
| `refuse` | Si hay un secreto no manda nada y devuelve error. Para servicios en los que no se confía — p. ej. tiers gratis que **entrenan con lo que reciben** |
| `off` | Sin portero. Hay que escribirlo a mano, avisa por log y deja `musubi doctor` en rojo |

Un modo desconocido apaga el pilar entero (falla-cerrado): una config mal escrita no puede terminar
en «sin protección».

```bash
musubi doctor --check cognition_gateway
musubi doctor --check embedding_gateway
```

### El dial de potencia

Una sola perilla en vez de cuatro:

```yaml
cognition:
  effort: balanced   # eco | balanced | turbo
```

| | `eco` | `balanced` | `turbo` |
|---|---|---|---|
| Juez del recall | apagado | apagado | **prendido** (top-K 12) |
| TTL del caché | 1 día | 1 hora | 15 min |

Dos cosas que no son obvias y son a propósito:

- **`balanced` deja el juez apagado.** Es el default y tiene que ser el que no sorprende: el juez
  corre en el camino caliente del recall. Un default que lo enciende no es "balanceado".
- **Más potencia ⇒ TTL más corto.** Quien pide `turbo` quiere respuestas frescas y las paga; quien
  pide `eco` prefiere una de ayer antes que una llamada.

**Lo que escribas a mano le gana al dial.** Si ponés `read_time_rerank: false` y `effort: turbo`, el
juez queda apagado. Agregar `effort` a una config existente nunca le cambia el comportamiento en
silencio, y sin `effort` no se aplica ningún preset.

### Medir si todo esto sirve

```
musubi_cognition_stats
```

Devuelve hits/misses y tasa de acierto del caché, cuántas veces actuó el portero y qué **tipos** de
secreto tapó —nunca los valores—, y las escaladas del router con los circuitos abiertos. Read-only:
leer no resetea nada.

Es una tool y no un check de `musubi doctor` por un motivo concreto: los contadores viven en memoria
del **daemon**, y el CLI es otro proceso. El doctor reportaría ceros para siempre — un número
convincente y falso.

### El caché de cognición

Una pregunta idéntica no se paga dos veces. Se configura con `cognition.cache` y nace encendido
cuando hay motor real.

Es **exacto**, no semántico: no busca preguntas parecidas. Un hit por similitud devolvería la
respuesta de *otra* pregunta, y eso necesita su propio umbral medido antes de encenderlo.

Dos detalles que valen:

- **Desaloja de a una** (LRU) al llegar a `max_entries`, no vaciándose entero.
- **No cachea errores.** Un rate-limit de 30 segundos cacheado quedaría servido todo el TTL.

Y uno que conviene saber: el caché va **por fuera** del portero, así que guarda prompts y respuestas
crudos **en memoria** — nunca en disco. Ponerlo adentro habría evitado eso, pero el contador de
marcadores del portero reintenta ante colisiones del texto crudo, y dos sesiones con el mismo prompt
tapado pueden numerar distinto: la respuesta cacheada volvería con el secreto equivocado repuesto.
### La cuarentena de escritura

El portero cuida lo que **sale**. Esto cuida lo que **entra**.

`musubi_ask` sintetiza texto con un LLM. Si esa respuesta se guarda con
`musubi_save_observation`, queda en la memoria indistinguible de una nota verificada a mano — y la
memoria es el producto. Por eso todo lo que generó un modelo entra por otra puerta:

```
musubi_save_observation      → human           visible en el recall
musubi_propose_observation   → llm:<modelo>    EN CUARENTENA: invisible al recall,
                                                no se promueve a shared,
                                                no viaja al cerebro central
        │
        ├── musubi_corroborate ──→ visible, PERO conserva el sello
        └── musubi_discard_proposal ──→ archivada: invisible, y la purga la borra
```

**El sello es por dónde entraste, no lo que dijiste ser.** `musubi_propose_observation` no expone
parámetro de procedencia: lo escribe ella. Un modelo no puede declararse `human` porque la puerta
por la que escribe no tiene esa perilla.

Corroborar **no lava la procedencia**. Un `llm:groq/llama-3.3` corroborado sigue diciendo de dónde
salió, y el recall lo sigue marcando. Si corroborar limpiara el sello, duraría hasta la primera vez.

No confundir con dos cosas parecidas:

| | Qué responde |
|---|---|
| `provenance` | **qué clase de proceso** generó el contenido (`human` / `deterministic` / `llm:<modelo>`) |
| `author` | **qué credencial** lo escribió — un agente-LLM y una persona usan la misma, así que no distingue |
| `musubi_promote` | otro eje: `local → shared`, o sea si viaja al cerebro central |

El recall marca **sólo** lo que no es `human`. Si todas las memorias llegaran etiquetadas, la
etiqueta sería ruido de fondo y dejaría de leerse.

Sin llamar a la tool nueva no hay una sola fila en cuarentena y todo se comporta como antes.

Lo que los porteros **no** cubren: datos sensibles **sin forma de secreto** (el nombre de un cliente,
una decisión de negocio). Eso es juicio semántico, no detección determinista.

### Flota de motores y circuit breaker

En vez de un motor único podés declarar una **flota ordenada**. El router prueba de arriba a abajo,
saltea los que están caídos y **escala de tier** cuando uno se niega:

```yaml
cognition:
  fleet:
    - name: groq
      provider: openai-compat
      endpoint: https://api.groq.com/openai/v1
      model: llama-3.3-70b-versatile
      auth_token_env: GROQ_API_KEY
      tier: free        # free (default) | private
    - name: max
      provider: openai-compat
      endpoint: http://127.0.0.1:4000/v1
      model: claude-sonnet-4-5
      tier: private
  breaker:
    failures: 3
    cooldown_seconds: 60
```

`tier: free` significa «no confío en este servicio», y hace que su portero nazca en **`refuse`**. La
consecuencia es la regla que hace todo esto usable:

```
Ask("… la clave es AKIA… …")
  ├─ groq (free, refuse)   ──► se niega, NO salió a la red   → el router escala
  └─ max  (private, scrub) ──► sale tapado, responde
```

Un secreto **nunca** llega a un servicio que entrena con lo que recibe — y si no hay ningún motor
`private`, no se manda a ninguno: el router se agota y todo degrada a model-free. El router no sabe
qué es un secreto; sólo sabe qué hacer cuando un motor dice «esto no lo mando».

Un motor que falla `failures` veces seguidas queda fuera de la rotación por `cooldown_seconds`, y
después recibe **una sola** llamada de prueba. **Negarse por política no cuenta como falla**: un
motor que rechaza un secreto está sano, y si contara, tres prompts con secretos apagarían un motor
perfectamente bueno.

Si toda la flota está caída, la cognición devuelve un error explícito y Musubi sigue funcionando
model-free. El LLM es un acelerador, nunca el camino crítico.

> El catálogo curado y el catálogo cosechado del marketplace viven en el repo
> [`musubi-skills`](https://github.com/codeabraham16/musubi-skills); por eso el sourcing funciona
> sin que mantengas un índice local. Apuntá `catalog_url` a tu propio repo para curar el tuyo.

Otros bloques disponibles (con defaults): `maintenance` (consolidación + olvido + retención),
`graph`, `conflicts`, `pipeline`, `multiagent`, `vector_index` (índice IVF), `startup`, `update`,
`sync` (cerebro central) y `service` (transporte HTTP opt-in).

`service` tiene seguridad por capas y conviene no resumirla como «solo loopback»: con un bind
loopback (el default) no exige auth y se defiende del DNS-rebinding validando Host y Origin en TODAS
las puertas de persona — esa defensa cuelga de que no haya credencial, no del bind; con un
bind **no-loopback** exige un bearer token (`service.auth_token_env`) y **se niega a arrancar sin
él**. Es el camino por el que corre un cerebro central, y ahí el servidor además fuerza la redacción
del lado del servidor.

---

## Referencia de CLI

```
Instalación
  setup [--agent <claude|cursor>]   Inyecta Musubi en el proyecto (workspace + MCP + hooks)
  init                              Inicializa solo el workspace .musubi/ (config + DB)
  provision [--brain ...]           Une esta máquina al cerebro central (red + .mcp.json + verificación)

Servidor MCP
  daemon                            Servidor MCP sobre stdin/stdout (lo usa el agente)
  cerebro                           Canal MCP (stdio) al cerebro CENTRAL: consulta en vivo, no replica
  serve [--addr host:port]          Servidor MCP sobre HTTP (modo servicio, opt-in)
                                    loopback: sin auth · no-loopback: EXIGE bearer token

Memoria
  maintain                          Fusiona casi-duplicados y archiva memorias frías
  backup [--out <dir>]              Snapshot consistente de la base (VACUUM INTO)
  token <new|list|revoke>           Gestiona el registro de identidad del cerebro (tokens por-miembro)
  embed                             Rellena los embeddings pendientes de la base
  conflicts <backfill|shadow>       Reconstruye el desglose de relaciones · lee el modo sombra
  doctor                            Diagnostica/repara la base de memoria
  export [--out <ruta>]             Vuelca un snapshot JSON (salud + tokens + grafo) para dashboards
  dashboard [--addr ...] [--no-open] UI local de la memoria en vivo (solo lectura · loopback · 0 tokens)
  calibrate [--apply]               (opt-in) Afina el estimador de tokens (requiere ANTHROPIC_API_KEY)

Catálogo de skills
  catalog validate                  Valida un index.json de catálogo
  catalog merge <url>               Obtiene y fusiona un catálogo remoto
  catalog harvest                   Cosecha un catálogo estático del marketplace

Ingesta
  ingest [--as ...] [--save] <url>  Convierte un link (video/red social/artículo) en texto

Binario
  update                            Descarga el último release, verifica checksum y se auto-reemplaza
  fetch <url>                       Baja una URL del tailnet a stdout (transporte de auto-update)
  receipt <emit|check|show>         Gate de entrega: el push exige un recibo para ESTA huella
  version                           Muestra la versión del binario

Hooks (uso interno de Claude Code)
  detect [--hook-mode]              SessionStart: auto-descubrimiento + priming
  turn --hook-mode                  UserPromptSubmit: inyecta contexto relevante al prompt
  precheck --hook-mode              PreToolUse: gist antes de leer; radio de impacto antes de editar
  capture --hook-mode               Stop: captura los commits nuevos como memoria
  precompact --hook-mode            PreCompact: avisa de bajar lo durable antes de que se resuma
```

`musubi daemon` habla JSON-RPC 2.0 por stdin/stdout y respeta `MUSUBI_HOME` para fijar el
workspace (por defecto, el directorio del proyecto vía `CLAUDE_PROJECT_DIR`).

**Para hablar con un cerebro central** —lo que habilita el bloque «Sync híbrido», el de «Identidad y
acceso» y el comando `cerebro`— hacen falta dos variables de entorno:

| Variable | Qué es |
|---|---|
| `MUSUBI_CENTRAL_URL` | la URL del cerebro (ej. `http://100.79.126.62:7717`). Sin ella, el canal al central no arranca |
| `MUSUBI_TOKEN` | el token por-miembro que emite `musubi token new`; de él sale el `project_id` del que escribe |

`musubi provision` las deja configuradas y verifica la conexión de punta a punta.

---

## Búsqueda semántica (embeddings)

La búsqueda semántica es **opcional**. Con `provider: none` (default), `musubi_search_semantic`
responde con un error explícito sugiriendo la búsqueda por palabra clave; todo lo demás funciona.

| Provider | Cómo |
|----------|------|
| `ollama` | Local, sin API key. `ollama pull nomic-embed-text` y poné `embedding.provider: ollama`. El server llama a `POST {base_url}/api/embeddings`. |
| `openai` | API de OpenAI **o cualquier servidor compatible** (LM Studio, vLLM, LocalAI, Together…). `export OPENAI_API_KEY=…`, ajustá `model`/`dimensions` y apuntá `base_url`. |

Los agentes siempre pasan **texto**, nunca vectores. La API key se lee de la env var nombrada en
`api_key_env` y **nunca se guarda en el YAML**.

### `musubi calibrate` — gratis y opcional

El estimador de tokens trae divisores calibrados de fábrica. Si querés afinarlos a tu corpus,
`musubi calibrate` los mide contra el endpoint **`count_tokens` de Anthropic**, que **no se
factura** (cuenta tokens, no genera texto). Es opt-in (requiere `ANTHROPIC_API_KEY`), de una sola
vez (`--apply` persiste los divisores) y es la **única** parte de Musubi que hace red a Anthropic.
**El server MCP nunca llama a la API**: sigue 100 % offline y model-free.

---

## Desarrollo

```bash
go build -o musubi ./cmd/musubi   # compilar (capado: ver «Desde fuente»)
go test ./...                     # suite completa
go test -race ./...               # con detector de carreras (como en CI)

# el grafo de código POLYGLOT vive detrás de un build tag, y CI lo corre aparte:
TAGS='treesitter grammar_subset grammar_subset_typescript grammar_subset_tsx grammar_subset_javascript grammar_subset_python'
go build -tags "$TAGS" ./cmd/musubi
go test  -tags "$TAGS" ./internal/codeintel/ ./internal/mcp/
```

```
cmd/musubi/        # CLI + hooks: setup, init, detect, turn, precheck, daemon, doctor, update…
internal/
  bootstrap/       # inyección: MergeMCPServer + MergeClaudeSettings (hooks)
  config/          # carga de config.yaml + defaults por bloque
  detector/        # DetectStack + ExtractDeps (manifests, mtime cache)
  embedding/       # Provider: Ollama + OpenAI-compatible + Noop
  logx/            # logging estructurado a stderr
  mcp/             # servidor JSON-RPC 2.0 + las 94 herramientas MCP (96 registradas − 5 dormidas)
  memory/          # SQLite: observaciones, FTS5, embeddings, grafo, índice IVF,
                   #   telemetría, code memory, ledger de tokens, workflows
  selfupdate/      # `musubi update`: descarga + checksum + auto-reemplazo
  skills/          # resolver dinámico de skills (triggers + capabilities)
  skillsource/     # catálogo curado + marketplace (fetch, gate de aplicabilidad, cosecha)
```

Convenciones, checks de CI y flujo de release en [CONTRIBUTING.md](CONTRIBUTING.md).

---

## Estado y roadmap

Núcleo maduro y cubierto con tests (`-race` en CI). Ya implementado y endurecido: memoria híbrida,
grafo de conocimiento, memoria de código, índice vectorial IVF a escala, gobernador de tokens,
auto-descubrimiento de skills, marketplace de Agent Skills, motor de workflows DAG, pizarra
multi-agente y pipeline por fases.

Diferido a propósito (con base ya presente):

- **Loop de auto-corrección hot-patch** (telemetría → parche automático → reintento). Hoy existe
  el registro y la resolución de telemetría, surfaceada proactivamente antes de editar un archivo.
- **Firma de código del binario** (eliminar el aviso de SmartScreen en Windows).

---

## Documentación

- [CHANGELOG.md](CHANGELOG.md) — historial de versiones (Keep a Changelog).
- [CONTRIBUTING.md](CONTRIBUTING.md) — setup de desarrollo, checks de CI, convenciones y release.
- [docs/MCP_SDK_Evaluation.md](docs/MCP_SDK_Evaluation.md) — por qué el server usa JSON-RPC a mano.
- [docs/Roadmap_spec-kit_adoption.md](docs/Roadmap_spec-kit_adoption.md) — orquestación DAG, multi-agente y templates SDD.
- [LICENSE](LICENSE) — MIT.
