# Governance Chaos Harness

[![CI](https://github.com/MonikaDvorackova/governance-chaos-harness/actions/workflows/ci.yml/badge.svg)](https://github.com/MonikaDvorackova/governance-chaos-harness/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-lightgrey.svg)](LICENSE)

## Overview

Deterministic randomized testing of the fail-closed approval invariant. Mutates event order, duplicates gates, and injects rejections across 50,000 sequences.

## Quickstart

```sh
go run .
```

## Verification

```sh
go test ./...
```

## Scope and limitations

Synthetic deterministic sequences; no distributed delivery or persistent state.

## Portfolio

Part of the [engineering prototype collection](https://github.com/MonikaDvorackova/MonikaDvorackova/blob/main/ENGINEERING.md).
