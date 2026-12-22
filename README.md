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
## Regras da auditoria

- Cada arquivo em `logs/*.json` deve conter um array de eventos. O [leitor](internal/logfile) soma uma ocorrência por registro usando o valor de `type` como chave. Eventos iguais contam separadamente.
- Um arquivo ilegível ou com JSON inválido contribui com uma unidade para `_errors`. Os outros arquivos continuam no processamento.
- Com menos de dois leitores, o [agregador](internal/audit) percorre os arquivos em sequência. Com dois ou mais, distribui os caminhos por canal e consolida as contagens parciais até o encerramento de todos os leitores.

## Exemplo de execução

Os dois arquivos de exemplo contêm três eventos. Execute a leitura com quatro trabalhadores e depois com apenas um. As duas execuções devem produzir dois logins e um logout.

![Comparação das contagens paralela e sequencial](docs/fluxo/1.png)
<!-- /fluxo -->
