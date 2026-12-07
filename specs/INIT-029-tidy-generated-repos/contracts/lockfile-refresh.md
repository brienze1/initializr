# Contract: `make templates-gomod` (`go run ./scripts/lockfiles`)

## Inputs

`templates/go/catalog.json` (available entrypoints, runtimes, integrations, options, `pairs`).

## Behaviour

1. Build initializr; generate one repository per **atom** (base per option assignment, base + one add-on, pair atoms
   for `"pairs": true` integrations) and tidy each.
2. Raise every requirement to the highest version seen across atoms, re-seed and re-tidy until stable
   (≤ 5 rounds, otherwise fatal).
3. Write `templates/go/modules/<atom>/go.mod.lock` and `go.sum` for every atom; previous modules move to the temp dir.

## Removed

- No generation/tidy of block combinations.
- No `templates/go/modules/corrections.json`; the script never writes it and the renderer never reads it.

## Output

`locked <atom>` per atom, then `locked N atoms` and the location of the previous lockfiles. Run time scales with the
atom count only.
