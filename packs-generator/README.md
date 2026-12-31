# Cube Packs Generator

A small Go utility that generates collated draft packs from a [CubeCobra](https://cubecobra.com) cube, in a plain text format for use with [Draftmancer](https://draftmancer.com).

## How It Works

1. Fetches the cube's mainboard from the CubeCobra API.
2. Groups cards by color category, preferring a category customized in CubeCobra over the card's default.
3. Fills the seeded slots of every pack.
4. Fills the remaining slots of every pack at random from the leftover cards.

Each card in the mainboard is used at most once across all packs.

### Pack Collation

Each pack has 15 cards:

| Slot                               | Cards     |
|------------------------------------|-----------|
| White, blue, black, red, and green | 2 of each |
| Land                               | 1         |
| Multicolor                         | 1         |
| Any remaining card                 | 3         |

Colorless cards have no seeded slot, so they only appear in the last three slots.

## Prerequisites

- [Go](https://go.dev) 1.25+ for local builds and runs.
- [Task](https://taskfile.dev) if you want to use the included `Taskfile.yml`.
- [Docker](https://docs.docker.com/get-started/) if you want to run the generator in a container.

## Usage

Run these commands from the `packs-generator` directory.

### Run with Go

Packs are printed to standard output.

```bash
go run . -cubeID <cube-id> -packCount 24 > cubePacks.txt
```

| Flag         | Required | Default | Description                 |
|--------------|----------|---------|-----------------------------|
| `-cubeID`    | Yes      |         | CubeCobra cube ID           |
| `-packCount` | No       | `24`    | Number of packs to generate |

### Run with Task

```bash
task run
```

### Run with Docker via Task

```bash
task run-docker
```

Both tasks accept these variables, for example `task run PACK_COUNT=12`:

| Variable      | Default                                | Description                 |
|---------------|----------------------------------------|-----------------------------|
| `CUBE_ID`     | `d8b9e896-d66d-4cf8-9c59-f752d78d27ac` | CubeCobra cube ID           |
| `PACK_COUNT`  | `24`                                   | Number of packs to generate |
| `OUTPUT_PATH` | `cubePacks.txt`                        | File to write the packs to  |

A successful run overwrites the file at `OUTPUT_PATH`.

### Run with GitHub Actions

Run the `Generate Cube Packs` workflow manually from the Actions tab, optionally setting `cube_id` and `pack_count`. The packs are uploaded as an artifact named `cube-packs`.

### Build the Binary

```bash
task build
```

## Output

One card name per line, with a blank line between packs:

```text
Guide of Souls
Fiend Hunter
Mana Leak
...

Lunarch Veteran
Abuelo's Awakening
The Wondrous Wasp
...
```

## Limitations

The cube needs enough cards to fill every pack: for each pack, 2 cards of each color, 1 land, 1 multicolor card, and 3 others. The generator crashes if it runs out of cards in any of these groups.
