![Laravel Go CCPA](banners/laravel-go-ccpa.png)

# Laravel Go CCPA

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-ccpa?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ccpa/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-ccpa/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ccpa/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-ccpa?style=flat-square)](LICENSE.md)

CCPA/CPRA (California Consumer Privacy Act) core for [Laravel for Go](https://go.laravel.com): personal and sensitive personal information, the 11 statutory categories of personal information, and whether a column is sold or shared, typed on each column, on top of the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine (inventory, export, anonymization, retention, audit log, consent ledger).

Go port of [jeffersongoncalves/laravel-ccpa](https://github.com/jeffersongoncalves/laravel-ccpa).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-ccpa
```

Register `ccpa.New` instead of `privacy.New`: it is the same engine (models, purposes, the `privacy_*` migrations and `privacy:*` commands), keyed with `CCPA_HASH_KEY`.

```go
import (
	"github.com/jeffersongoncalves/laravel-go-ccpa"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

laravel.Options{
	Packages: []laravel.Package{ccpa.New(func(cfg *privacy.Config) {
		cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
			ccpa.Describe(privacy.Field{Column: "email", Anonymize: privacy.Hash},
				ccpa.Details{PICategory: ccpa.Identifiers, Purpose: "marketing", Shared: true}),
			ccpa.Describe(privacy.Field{Column: "location"},
				ccpa.Details{Category: ccpa.Sensitive, PICategory: ccpa.Geolocation}),
		}}}
	})},
}
```

| Env | Default | |
|---|---|---|
| `CCPA_HASH_KEY` | `PRIVACY_HASH_KEY`, then `APP_KEY` | Key of the `Hash` strategy's HMAC-SHA256 |

## Usage

The category, PI category, purpose and the `sold` / `shared` flags land in the inventory (`privacy:inventory`); everything else is the engine's:

```go
p := privacy.From(ctx)
p.Inventory()                        // one row per column, with category/pi_category/purpose/sold/shared
p.Export(ctx, "Customer", 1)         // right to know (§1798.110)
p.Anonymize(ctx, "Customer", 1)      // right to delete (§1798.105), tombstoned and audited

ccpa.PICategories                    // the 11 categories, (A) to (K)
ccpa.ParsePICategory("geolocation")  // ccpa.Geolocation, true
```

Errors come back as `error` (unknown model, missing record, no hash key, query errors).

Differences from the PHP package: columns are declared on a `privacy.Model` (no `#[PersonalData]` attribute or model trait), and the anonymize strategies are the engine's `privacy.Strategy`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
