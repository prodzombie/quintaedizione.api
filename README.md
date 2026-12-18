# Quinta Edizione API

A REST API for Dungeons & Dragons 5th Edition, written in Go.

## 1. Setup and local development

#### Catalog languages

All HTTP and gRPC catalog reads support English and Italian for the configured SRD edition. Send the HTTP header `Accept-Language: it` or the gRPC metadata entry `accept-language: it`. Regional and weighted preferences are supported. Requests without a supported preference use English.

Use the same language on subsequent pages. Names and their sort order depend on the language. Resource slugs are identical across languages.

## Requirements

- Go 1.25 or later
- Podman and a Compose provider

### Quick start

```bash
# 1. Copy the configuration file
cp .env.example .env

# 2. Start MongoDB
make docker-up

# 3. Import the English and Italian SRD data
MONGODB_URI=mongodb://127.0.0.1:27017 MONGODB_DATABASE=quintaedizione go run ./cmd/import-srd

# 4. Start the API
make run
```

The API is available at `http://localhost:8080` and serves edition `5.5e` by
default. To use Docker Compose, run `make docker-up COMPOSE="docker compose"`.
To update a database that has already been imported, repeat step 3 before
starting this API version. The import replaces `index` with `slug` in documents
and references while preserving existing UUIDs.

Search builds an immutable in-memory projection the first time each language is
queried. Restart the API after importing catalog changes so the search
projection is rebuilt; a running process does not watch importer updates.

### Docker Hub releases

Set the repository Actions secrets `DOCKER_USERNAME` and `DOCKER_PASSWORD`
using a Docker Hub account and a token with write access to `quintaedizione-api`.
After tests pass, pushes to `main` publish `<username>/quintaedizione-api:<commit SHA>`.
Pull requests build and test the same image locally on the runner.

The default command runs the API. Override it with `./import-srd` to populate
both editions in the same database using `MONGODB_URI` and `MONGODB_DATABASE`.
To verify a release locally, run `sh scripts/test-image-import.sh <image>`.
This imports twice into a temporary MongoDB container.

### Make commands

| Command | Description |
| --- | --- |
| `make build` | Compile the application |
| `make run` | Start the API (with MongoDB) |
| `make test` | Run unit tests |
| `make test-e2e` | Run end-to-end tests |
| `make bench` | Run benchmarks |
| `make loadtest` | Run the load test |
| `make docker-up` | Start the containers |
| `make docker-down` | Stop the containers |
| `make fmt` | Format the code |
| `make vet` | Run static analysis |
| `make clean` | Remove the `bin` directory |

### Configuration

Configuration is provided through environment variables. See `.env.example`
for the complete list.

| Variable | Default | Description |
| --- | --- | --- |
| `API_PORT` | `8080` | HTTP server port |
| `GRPC_ADDR` | `127.0.0.1:50051` | gRPC listen address |
| `GRPC_PORT` | `50051` | gRPC port published locally by Compose |
| `MONGODB_URI` | — | MongoDB connection URL (required) |
| `MONGODB_DATABASE` | `quintaedizione` | MongoDB database name |
| `SRD_EDITION` | `5.5e` | Edition served by the API: `5e` or `5.5e` |
| `API_KEY` | — | API key (required in production) |
| `RATE_LIMIT_RPM` | `60` | Requests per minute per IP address |
| `RATE_LIMIT_ENABLED` | `true` | Enable or disable rate limiting |
| `CORS_ALLOWED_ORIGINS` | `*` | Allowed CORS origins |

### Authentication

Endpoints under `/v1/*` require the `X-API-Key` header when `API_KEY` is set.

```bash
curl -H "X-API-Key: your-secret-key" http://localhost:8080/v1/classes
```

For local development, leave `API_KEY` empty in `.env` to disable
authentication.

## 2. Classes module (reference implementation)

The `classes` module is the first domain module and serves as the example for
future modules. It follows hexagonal architecture:

```
internal/classes/
├── models.go          # Typed SRD models (Class, Subclass)
├── ports.go           # Repository port (interface)
├── service.go         # Business logic
├── errors.go          # Domain errors
├── outbound/
│   └── mongo.go       # MongoDB repository adapter
└── inbound/
    ├── http.go        # HTTP adapter (chi handlers)
    └── responses.go
```

The domain defines the `Repository` interface; the persistence adapter
implements it. The service and HTTP handlers depend on interfaces rather than
concrete implementations.

Class and subclass records follow the SRD data for the selected edition. JSON
keys use English `snake_case`; descriptive values follow the language of the
imported data. Classes, subclasses, and SRD references expose a `slug` field.
`hit_die` is numeric, and each subclass includes a reference to its `class`.

### Endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/health` | Health check |
| GET | `/swagger` | OpenAPI documentation |
| GET | `/v1/classes` | List classes |
| GET | `/v1/classes/{class_slug}` | Class detail and progression |
| GET | `/v1/classes/{class_slug}/subclasses` | List subclasses |
| GET | `/v1/classes/{class_slug}/subclasses/{subclass_slug}` | Subclass detail |
| GET | `/v1/search?q={fragment}` | Search catalog names and descriptions |
| GET | `/v1/damage-types/{damage_type_slug}` | Damage Type detail |
| GET | `/v1/conditions/{condition_slug}` | Condition detail |
| GET | `/v1/alignments/{alignment_slug}` | Alignment detail |
| GET | `/v1/languages/{language_slug}` | Language detail |
| GET | `/v1/rules/{rule_slug}` | Rule detail (5e) |
| GET | `/v1/monsters/{monster_slug}` | Monster detail |
| GET | `/v1/spells/{spell_slug}` | Spell detail |
| GET | `/v1/poisons/{poison_slug}` | Poison detail (5.5e) |
| GET | `/v1/magic-items/{magic_item_slug}` | Magic Item detail |
| GET | `/v1/equipment/{equipment_slug}` | Equipment detail |
| GET | `/v1/proficiencies/{proficiency_slug}` | Proficiency detail |
| GET | `/v1/ability-scores/{ability_score_slug}` | Ability Score detail |
| GET | `/v1/skills/{skill_slug}` | Skill detail |
| GET | `/v1/feats/{feat_slug}` | Feat detail |
| GET | `/v1/races/{race_slug}` | Race detail (5e) |
| GET | `/v1/species/{species_slug}` | Species detail (5.5e) |
| GET | `/v1/backgrounds/{background_slug}` | Background detail |

Every top-level resource in this table also supports GET on its collection path.

Search returns up to 20 results, with name matches before description matches.
Description matches include excerpt segments, and the segment marked `match`
contains the exact text to highlight. An omitted fragment or one shorter than
three Unicode code points returns HTTP 200 with `{"items":[]}`. Responses vary by `Accept-Language`;
the selected language uses the same negotiation rules as catalog detail reads.
The gRPC equivalent is `search.v1.SearchService/Search`, with the selected
language supplied as `accept-language` metadata.
For example, `GET /v1/spells?$limit=2` returns spell summaries in `items`,
each with a `slug` and `name`. Fetch the detail path for the full record.
A collection with no matches in the configured edition returns `{"items":[]}`.

Subclass detail includes a `levels` array ordered by class level. Each entry
contains the level number and the granted features with their slugs, names and
descriptions. A subclass with no recorded levels returns `"levels": []`.

Class detail exposes `events` describing the grants for starting a class,
entering a class through multiclassing, and gaining each class level. Each event
contains `grants` and independent `choices` pools. Proficiency choices include
the IDs of eligible options. Nested choices, such as tools or equipment, retain
their original typed tree in the `source` field. Saving throws appear once in
the `starting_class` event even when the source also lists them among
proficiencies.

The detail response includes one definition for each feature in `features`.
`class_level` events refer to definitions through `grants.feature_ids`, and
`subclass_slug` scopes an event to the relevant subclass branch. `Rage` has
class-level scales for maximum uses, bonus damage, and recovery in a
machine-readable form. Tracking current resource values remains the client's
responsibility.

`progression.subclasses` retains descriptive subclass data. Levels and features
are represented by events and shared definitions, so feature descriptions are
not repeated at every level. Class detail also retains other typed SRD fields
available for the edition, such as `primary_ability`, `spellcasting`, and
`spells`. Multiclass prerequisites appear in the `multiclass_entry` event.

```json
{
  "slug": "barbarian",
  "name": "Barbarian",
  "hit_die": 12,
  "events": [
    {
      "type": "starting_class",
      "grants": {
        "saving_throws": ["str", "con"],
        "proficiencies": [],
        "skill_proficiencies": [],
        "equipment": [],
        "feature_ids": []
      },
      "choices": []
    },
    {
      "type": "class_level",
      "level": 1,
      "grants": {
        "saving_throws": [],
        "proficiencies": [],
        "skill_proficiencies": [],
        "equipment": [],
        "feature_ids": ["rage"]
      },
      "choices": []
    }
  ],
  "features": [
    {
      "slug": "rage",
      "name": "Rage",
      "description": "...",
      "resource": {
        "name": "rage",
        "recovery": [{"rest": "long_rest", "amount": "all"}]
      },
      "scales": [
        {"class_level": 2, "maximum_uses": 2, "unlimited": false, "damage_bonus": 2}
      ]
    }
  ],
  "progression": {
    "subclasses": []
  }
}
```

### Query parameters

| Parameter | Type | Description |
| --- | --- | --- |
| `name` | string | Filter by name (up to 100 characters) |
| `source` | string, repeatable | Filter by reference source (up to 10 values) |
| `sort` | string | Sort order: `asc` or `desc` |
| `$limit` | integer | Items per page (1–100, default 20) |
| `$after` | string | Cursor from the previous page |

Domain filters combine with name, source, sorting and pagination. Different
keys must all match. Repeating a spell level selects any of those levels.
Keep the same filters when following a cursor.

| Resource | Example |
| --- | --- |
| Classes | `/v1/classes?saving_throw=wis` |
| Skills and proficiencies | `/v1/skills?ability=dex`, `/v1/proficiencies?class=wizard` |
| Races and species | `/v1/races?size=Small`, `/v1/species?size=Small` (includes selectable sizes) |
| Backgrounds and feats | `/v1/backgrounds?feat=magic-initiate`, `/v1/feats?type=origin` |
| Equipment and magic items | `/v1/equipment?category=martial-melee-weapons`, `/v1/magic-items?rarity=rare` |
| Poisons | `/v1/poisons?type=injury` |
| Spells | `/v1/spells?class=wizard&level=1&school=divination&ritual=true` |
| Monsters | `/v1/monsters?type=beast&min_cr=0.25&max_cr=0.5` (inclusive bounds) |
| Rules and languages | `/v1/rules?parent=combat`, `/v1/languages?rare=false` |

Monster detail responses retain the imported stat block keys. Classification
and challenge rating are available as `type` and `challenge_rating`; rewards
use `xp`. Armor, defenses, movement, senses, and action groups use typed
objects. Edition-specific fields such as 2014 `subtype` and 2024 `gear` or
`xp_in_lair` are omitted when absent. Action option sets and spellcasting
entries are described in the served OpenAPI schema.

A record with a missing field does not match that filter. For example, both
rarity filters return an empty language list in 5e, whose records lack the
5.5e rarity flag.

For example, filter by name and pass multiple source values:

```bash
curl --get 'http://localhost:8080/v1/classes' \
  --data-urlencode 'name=barbarian' \
  --data-urlencode 'source=DND 2024' \
  --data-urlencode 'source=DND 2014'
```

Lists sort by name and break ties by slug in the same direction.
The `/v1/classes` response contains classes in `items`. To continue a list, pass
`next_cursor` as `$after` in the next request with the same filters and sort
order. The final page omits `next_cursor`. Subclass list responses contain the entries in `subclasses`.

### gRPC

Each catalog resource has a detail RPC and a list RPC in its slice's
versioned [protobuf package](api/proto). Detail requests take a slug.
List RPCs return a page of slug and name summaries for the configured
edition in `items`, ordered by name and then slug. For subclasses, pass
`class_slug` to both methods and the subclass `slug` to `GetSubclass`.
The standard health check service is available on the same listener.

```bash
buf curl --schema . --protocol grpc \
  --data '{"slug":"barbarian"}' \
  http://127.0.0.1:50051/classes.v1.ClassesService/GetClass

buf curl --schema . --protocol grpc \
  --data '{"pageSize":10,"level":0}' \
  http://127.0.0.1:50051/spells.v1.SpellsService/ListSpells
```

Omit `page_size` or send zero for 20 items per page. Sizes above 100 are
capped at 100. A negative size returns `InvalidArgument`. To continue, pass
the response's `next_page_token` as `page_token` on the same RPC with the
same edition, parent and filters. You may change the page size. An empty
`next_page_token` marks the final page.

`ListSpells` accepts an optional `level` from 0 to 9. The example lists
cantrips. Omit `level` to include every spell level.

If `API_KEY` is configured, add `-H "x-api-key: $API_KEY"` to the call. The
local listener uses cleartext HTTP/2. For remote access, use a gRPC proxy that
terminates TLS.

To regenerate Go stubs with Buf 1.76.0 and the Go plugins on your `PATH`:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
buf lint
buf generate
```

### Migration for API callers

Callers moving from the previous Italian API names should update these values:

| Previous name | Current name |
| --- | --- |
| `/v1/classi` | `/v1/classes` |
| `/v1/classi/{slug-classe}` | `/v1/classes/{class_slug}` |
| `/v1/classi/{slug-classe}/sotto-classi` | `/v1/classes/{class_slug}/subclasses` |
| `/v1/classi/{slug-classe}/sotto-classi/{slug-sotto-classe}` | `/v1/classes/{class_slug}/subclasses/{subclass_slug}` |
| `nome` query parameter | `name` query parameter |
| `documentazione-di-riferimento` query parameter | Repeatable `source` query parameter |
| `classi.v1.ClassiService/GetClasse` | `classes.v1.ClassesService/GetClass` |
| `GetClasseRequest` | `GetClassRequest` |
| Go module `github.com/emiliopalmerini/quintaedizione.api` | `github.com/prodzombie/quintaedizione.api` |
| Go package path `internal/classi` | `internal/classes` |

Update generated gRPC clients from the new proto package and use its generated
`Class` message. REST clients should also update route templates and query
parameter names; `source` can be included more than once in the same request.

### Tests

```bash
# Unit tests
make test

# End-to-end tests (requires Docker)
make test-e2e

# Benchmarks
make bench

# Load test
make loadtest
```
