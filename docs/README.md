# mathrandhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/mathrandhelper.svg)](https://pkg.go.dev/github.com/solsw/mathrandhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/mathrandhelper)

Helpers for Go's [`math/rand/v2`](https://pkg.go.dev/math/rand/v2) package.

## Installation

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

Returns a [`*math/rand/v2.Rand`](https://pkg.go.dev/math/rand/v2#Rand) whose
underlying [`Source`](https://pkg.go.dev/math/rand/v2#Source) is backed by
[`crypto/rand`](https://pkg.go.dev/crypto/rand). This gives you the convenient
`*rand.Rand` API (`IntN`, `Float64`, `Shuffle`, `Perm`, …) drawing from a
cryptographically secure source instead of a seeded pseudo-random one.

Each call to the source reads 8 bytes from `crypto/rand.Reader` and interprets
them as a uniformly distributed `uint64`. The reader is buffered, so many small
draws do not each incur a separate system call. If the underlying reader ever
fails (which `crypto/rand.Reader` is documented not to do on supported
platforms), the source panics rather than silently returning a non-random value.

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

Fills `buf` with random bytes drawn from the top-level `math/rand/v2` generator.
A nil or empty slice is a no-op.

> Note: `RandomBuf` uses the package-level `math/rand/v2` generator, which is
> **not** cryptographically secure. For secret keys, tokens, nonces, and similar
> values, read directly from [`crypto/rand`](https://pkg.go.dev/crypto/rand)
> instead.

```go
buf := make([]byte, 18)
mathrandhelper.RandomBuf(buf)
fmt.Printf("%#v\n", buf)
```

## License

[MIT](../LICENSE) © 2023-2026 Oleg Subachev
