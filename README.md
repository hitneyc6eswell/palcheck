# palcheck

`palcheck` checks whether candidate strings read the same forward and backward after case, spaces, and punctuation are removed.

## Quick start

Install from source:

```sh
go install github.com/hitneyc6eswell/palcheck@latest
```

Check one candidate:

```sh
palcheck "a-man-a-plan"
```

Sample output:

```text
a-man-a-plan: not palindrome (normalized amanaplan)
```

Check several candidates and request JSON:

```sh
palcheck --json "A man, a plan" "ssh config" "Never odd or even"
```

The command prints a JSON report with normalized text and a boolean for each valid candidate.

## What it does

- Keeps Unicode letters and digits.
- Lowercases letters before comparison.
- Drops spaces, hyphens, punctuation, and other symbols.
- Compares the normalized rune sequence from both ends.
- Reports candidates that contain no letters or digits as errors.

The checker is intended for short command-line inputs, notes, and test fixtures. It does not attempt language-aware normalization or transliteration.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--json` | `false` | Emit a structured report instead of text lines |

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Every candidate was checked successfully |
| `1` | At least one candidate had no letters or digits |
| `2` | Usage or flag error |

## Output formats

Text mode prints one line per valid candidate:

```text
Never odd or even: palindrome (normalized neveroddoreven)
ssh config: not palindrome (normalized sshconfig)
```

JSON mode returns an object:

```json
{
  "results": [
    {
      "input": "Never odd or even",
      "normalized": "neveroddoreven",
      "palindrome": true
    }
  ]
}
```

Invalid candidates are listed in an `errors` array and do not appear in `results`.

## Development and tests

The project uses only the Go standard library.

```sh
go test ./...
go vet ./...
gofmt -w main.go pal.go pal_test.go
```

Tests cover normalization, punctuation-heavy inputs, JSON output, empty candidates, and command-line exit codes.

## Limitations and license

- Unicode letters are lowercased with `unicode.ToLower`; this is not full Unicode case folding.
- Combining marks and symbols are removed, not composed.
- Input size is bounded by available memory and normal command-line limits.

Released under the MIT license. See `LICENSE`.
