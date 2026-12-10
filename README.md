![Qevane Lens](assets/banner.svg)

# Qevane Archive

Local content-addressed evidence storage in Go.

## Usage

`go test ./...` then `go run . -dir .qevane-data -listen 127.0.0.1:8080`.

POST raw capsule JSON to `/objects`; GET `/objects/<sha256>` returns exact bytes. Object ID hashes the raw file bytes and is distinct from the capsule's canonical payload digest. Local service only; no distributed retention or proof verification is implemented. Do not expose without authentication, quotas and TLS.

## Ecosystem

[Lens](https://github.com/tryqevanedevs/qevane-lens) · [core](https://github.com/tryqevanedevs/Qevane-core) · [protocol](https://github.com/tryqevanedevs/Qevane-protocol) · [verifier](https://github.com/tryqevanedevs/Qevane-verifier) · [indexer](https://github.com/tryqevanedevs/Qevane-indexer) · [sdk](https://github.com/tryqevanedevs/Qevane-sdk) · [archive](https://github.com/tryqevanedevs/Qevane-archive) · [contracts](https://github.com/tryqevanedevs/Qevane-contracts) · [docs](https://github.com/tryqevanedevs/Qevane-docs)

Development baseline; no deployed network, partnerships, or production verification is implied.

Official project domain: [qevane.com](https://qevane.com).

[Developer portal source](https://github.com/tryqevanedevs/Qevane-docs) · Intended hostname: `docs.qevane.com` (activation pending).
