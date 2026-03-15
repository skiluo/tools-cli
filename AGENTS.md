# Project Structure

## Repository Overview

- This repository maintains tooling capabilities and related documentation, with a current focus on browser cookie export workflows.

## Directory Layout

- `export-browser-cookies/`: Browser cookie export capability
  - `SKILL.md`: Capability description and usage conventions
  - `scripts/`: Supporting scripts (Go module)
  - `cookie.json`: Example or output artifact
- `docs/`: Project documentation
  - `contracts/`: Dependency and contract-related documents

## Agent Working Notes

- Read existing docs and scripts in the target directory before making changes.
- Prefer incremental edits in existing files and directories.
- When changing scripts, keep `go.mod` and dependencies consistent.
- For documentation updates, place Chinese content in `README.ZH.md` and English content in `README`.
