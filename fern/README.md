# Contributing to Container Toolkit Documentation

The documentation for the toolkit is available at https://docs.nvidia.com/container-toolkit/.

The Fern project in this directory contains the three most-recent releases.
Edit the MDX files in `fern/versions/v<version>/pages/` and navigation in `fern/versions/v<version>.yml`.

For the under-development changes contributed to the `main` branch, edit `fern/versions/dev/pages/` and `fern/versions/dev.yml`.
The Dev version is published at `/container-toolkit/dev`.

## Preview Changes

Run these commands from the repository root with Node.js 22 or newer and `jq` installed.

```sh
npm install --global "fern-api@$(jq -er .version fern/fern.config.json)"
fern check --warnings
fern docs md check
fern docs broken-links --strict
fern docs dev
```

GitHub Actions runs the checks on documentation PRs.
CI creates a hosted preview after copy-pr-bot mirrors a trusted or maintainer-approved PR commit.
