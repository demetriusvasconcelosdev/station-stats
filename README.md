# Station Statistics

Stream temperature readings and compute the minimum, average and maximum for each weather station.

## Run locally

Use Go 1.25 or newer. Run `go run . -workers 4 testdata/sample.txt` or pipe a file into `go run .`. Each line contains a UTF-8 name of up to 100 bytes, a semicolon and a reading in the range −99.9 to 99.9 with one decimal digit.

The sample prints `{Manaus=27.0/30.0/33.0, Zürich=-1.2/-1.2/-1.2}`.

## Project structure

The domain handles fixed-point statistics. The parser decodes text. The application distributes bounded batches among workers and merges the results. Memory use depends on station cardinality and worker count. Input parsing is sequential. Ties round toward positive infinity.

## Verification

Run `go test -race ./...` and `go vet ./...`. Tests check rounding, invalid data and equality across worker counts. They use small fixtures and do not measure throughput on a billion rows.

<!-- fluxo -->
## Exemplo de execução

Cada linha associa uma estação a uma leitura. Para Manaus, 33,0 e 27,0 produzem mínima de 27,0, média de 30,0 e máxima de 33,0. A saída mantém as estações em ordem alfabética.

![Amostra de entrada e estatísticas por estação](docs/fluxo/1.png)
<!-- /fluxo -->
