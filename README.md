# tln-datalevin

[![CI](https://github.com/opentalon/tln-datalevin/actions/workflows/ci.yml/badge.svg)](https://github.com/opentalon/tln-datalevin/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

**Datalevin store plugin for [tln](https://github.com/opentalon/tln-language).**

The HTTP client for [`datalevin-server`](https://github.com/opentalon/tln-language/tree/master/datalevin-server) (the Clojure/JVM Datalog store), packaged as a tln **store** plugin — so a project selects Datalevin the Active-Record way, in `mod.tln` + `config/store.tln`, no Go:

```tln
# mod.tln
plugin "datalevin" "v0.1.0" store
```
```tln
# config/store.tln  (absent → in-memory; env resolves at run time)
store datalevin {
  url env "DATALEVIN_URL"        # e.g. http://localhost:8898
}
```
```tln
# rules.tln — detect/queries just use "the store"
detect "overdue" {
  for records where type == "vehicle" and attr "km" > 20000
  flag matching items
}
```
```bash
export DATALEVIN_URL=http://localhost:8898
tln bundle && tln run rules.tln
```

## Sidecar

Datalevin is a **sidecar**: the JVM `datalevin-server` runs separately and speaks HTTP; this plugin is only the client. Start the server, point `url` at it. It's the store leg alongside [tln-db](https://github.com/opentalon/tln-db) (gRPC/Go) — same `store` plugin shape, different transport.

## Where it fits

`tln-datalevin` is a **store** plugin (`FactStore`), selected via `config/store.tln`, alongside the tool plugins [tln-mcp](https://github.com/opentalon/tln-mcp) / [tln-io](https://github.com/opentalon/tln-io) and the engines [tln-prolog](https://github.com/opentalon/tln-prolog) / [tln-asp](https://github.com/opentalon/tln-asp). Core ships only the in-memory store; every other backend is a plugin. Design: [ADR 0013](https://github.com/opentalon/tln-language/blob/master/docs/design/0013-mod-tln-plugin-loading.md).

## License

Apache 2.0 — see [LICENSE](LICENSE).
