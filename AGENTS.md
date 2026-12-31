# plugin-group — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the `group` word's of this repository's
> [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/group.cue`.
- `/charly-check:check` — before a check is written or run.

## A question that was not answered is an error

*Enforces: C3 (D-GROUP-3).* **When:** you change how the verb looks at a group. **Do:** call a group
absent only when `getent` ends with 2, its answer for "not found", and answer every other failure as an error. Ask
`id` whether an account is in the group, because the list `getent` prints lacks the accounts whose primary group
it is. **Done when:** `TestThePluginSeesTheGroupsOfTheVenue` and
`TestThePluginAnswersAnErrorWhenNothingWasSeen` pass. *Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-GROUP-1, D-GROUP-2).* **When:** you change what a check may write under `group`.
**Do:** edit `#GroupCheck` in `schema/group.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#GroupCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesANameAndWhatTheGroupHas` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/group.cue` — the input the verb takes.
