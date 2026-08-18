# go-crap action

Run [go-crap](https://github.com/padiazg/go-crap) in GitHub Actions without installing the tool or a Go toolchain. The action executes the published `ghcr.io/padiazg/go-crap` Docker image against your checked-out code.

```yaml
jobs:
  crap:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: padiazg/go-crap-action@v0.5.1
        with:
          args: scan --fail-above --threshold 30
```

## Inputs

| Input | Description | Default |
|-------|-------------|---------|
| `args` | go-crap CLI arguments (subcommand included) | `scan` |
| `image-tag` | go-crap Docker image tag to run | `v0.5.1` |

The workspace is mounted at `/code` inside the container, so relative paths (e.g. `--output report.json`, `--baseline baseline.json`) resolve inside your repository.

## Examples

Fail when any function exceeds a threshold:

```yaml
- uses: padiazg/go-crap-action@v0.5.1
  with:
    args: scan --fail-above --threshold 30
```

Post inline annotations on the PR (use `--format github`):

```yaml
- uses: padiazg/go-crap-action@v0.5.1
  with:
    args: scan --format github --threshold 30
```

Generate a JSON report artifact:

```yaml
- uses: padiazg/go-crap-action@v0.5.1
  with:
    args: scan --format json --output crap-report.json
- uses: actions/upload-artifact@v7
  with:
    name: crap-report
    path: crap-report.json
```

## Versioning

The action version tracks the go-crap release it wraps: `go-crap-action@vX.Y.Z` runs the `ghcr.io/padiazg/go-crap:vX.Y.Z` image. Pin the action tag for predictable CI.

## Requirements

- A runner with Docker available (all GitHub-hosted `ubuntu-latest` runners).
