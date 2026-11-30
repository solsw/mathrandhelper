# mathrandhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/mathrandhelper.svg)](https://pkg.go.dev/github.com/solsw/mathrandhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/mathrandhelper)

Helpers for Go's [`math/rand/v2`](https://pkg.go.dev/math/rand/v2) package.

## Installation

Requires Go 1.26 or later.

```sh
go get github.com/solsw/mathrandhelper
```

```go
import "github.com/solsw/mathrandhelper"
```

## API

### `NewCryptoRand`

```go
func NewCryptoRand() *rand.Rand
```

Returns a [`*rand.Rand`](https://pkg.go.dev/math/rand/v2#Rand) backed by
[`crypto/rand.Reader`](https://pkg.go.dev/crypto/rand#Reader). Reuse the
generator for successive draws. Each `Uint64` call decodes eight buffered bytes
in big-endian order and reuses the same scratch space, avoiding a heap
allocation per draw. If the reader returns an error before supplying all eight
bytes, the source panics.

Use a separate generator per goroutine or synchronize access to a shared one.

```go
r := mathrandhelper.NewCryptoRand()

n := r.IntN(100)    // uniform in [0, 100)
f := r.Float64()    // uniform in [0.0, 1.0)
r.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
```

### `RandomBuf`

```go
func RandomBuf(buf []byte)
```

Fills exactly `len(buf)` bytes in place using the top-level `math/rand/v2`
generator. Any slice length is valid, including lengths that end partway
through an eight-byte draw. A nil or empty slice consumes no random values.

> Note: `RandomBuf` uses the package-level `math/rand/v2` generator, which is
> **not** cryptographically secure. For secret keys, tokens, nonces, and similar
> values, read directly from [`crypto/rand`](https://pkg.go.dev/crypto/rand)
> instead.

```go
buf := make([]byte, 18)
mathrandhelper.RandomBuf(buf)
fmt.Printf("%#v\n", buf)
```

## Tests

Run `go test ./...` from the module root. The tests use known byte sequences
to check decoding across short reads and verify that truncated input causes a
panic. They also check allocations on buffered draws and use guard bytes to
check slice boundaries when filling buffers.

## License

[MIT](../LICENSE) © 2023-2026 Oleg Subachev
