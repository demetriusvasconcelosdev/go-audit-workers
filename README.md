# Acelerando o Job de Auditoria

Count JSON log events with a bounded worker pool.

## Run locally

With Go 1.25 or newer, run `go test -race ./...` and `go run .`.

Each logs/*.json contains an array such as `[{"type":"login"}]`. Use `-workers 1` for sequential execution. The parallel variant uses channels. All records in supplied files are counted.

## Project structure

The audit package runs sequential or concurrent aggregation with an injected reader. The logfile package decodes JSON records.

## Verification

Run `go test -race ./...` and `go vet ./...`.

<!-- fluxo -->
## Exemplo de execução

Os dois arquivos de exemplo contêm três eventos. Execute a leitura com quatro trabalhadores e depois com apenas um. As duas execuções devem produzir dois logins e um logout.

![Comparação das contagens paralela e sequencial](docs/fluxo/1.png)
<!-- /fluxo -->
