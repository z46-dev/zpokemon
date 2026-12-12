package resolver

import (
	cryptorand "crypto/rand"
	"fmt"
	"math/big"
	mathrand "math/rand"
	"sync"

	"github.com/z46-dev/zpokemon/regulation"
)

// RandomSource supplies bounded random integers for battle outcomes.
type RandomSource interface {
	Intn(limit int) (value int, err error)
}

type cryptoRandomSource struct{}

type seededRandomSource struct {
	random *mathrand.Rand
}

// Resolver resolves supported actions using the selected battle rules.
type Resolver struct {
	mutex        sync.Mutex
	rules        *regulation.Regulation
	randomSource RandomSource
}

// New creates a resolver with cryptographically secure random outcomes.
func New(rules *regulation.Regulation) (resolver *Resolver) {
	resolver = NewWithRandomSource(rules, cryptoRandomSource{})
	return
}

// NewSeeded creates a resolver with a reproducible stream for tests and replay fixtures.
func NewSeeded(rules *regulation.Regulation, seed int64) (resolver *Resolver) {
	var source RandomSource = seededRandomSource{random: mathrand.New(mathrand.NewSource(seed))} // #nosec G404 -- explicit deterministic constructor for tests and replay fixtures.
	resolver = NewWithRandomSource(rules, source)
	return
}

// NewWithRandomSource creates a resolver using a caller supplied random stream.
func NewWithRandomSource(rules *regulation.Regulation, randomSource RandomSource) (resolver *Resolver) {
	if rules == nil {
		rules = regulation.Champions()
	}

	if randomSource == nil {
		randomSource = cryptoRandomSource{}
	}

	resolver = &Resolver{rules: rules, randomSource: randomSource}
	return
}

// Intn returns an unbiased cryptographically secure integer in [0, limit).
func (cryptoRandomSource) Intn(limit int) (value int, err error) {
	if limit <= 0 {
		err = fmt.Errorf("random limit must be positive")
		return
	}

	var result *big.Int
	if result, err = cryptorand.Int(cryptorand.Reader, big.NewInt(int64(limit))); err != nil {
		return
	}

	value = int(result.Int64())
	return
}

// Intn returns an integer from the explicitly seeded pseudorandom stream.
func (source seededRandomSource) Intn(limit int) (value int, err error) {
	if limit <= 0 {
		err = fmt.Errorf("random limit must be positive")
		return
	}

	value = source.random.Intn(limit)
	return
}

// randomIntn serializes access to a resolver's random source.
func (resolver *Resolver) randomIntn(limit int) (value int, err error) {
	resolver.mutex.Lock()
	value, err = resolver.randomSource.Intn(limit)
	resolver.mutex.Unlock()
	if err != nil {
		return
	}
	if value < 0 || value >= limit {
		err = fmt.Errorf("random source returned %d outside [0, %d)", value, limit)
	}
	return
}

// durationForRoll maps a random outcome to a bounded duration without narrowing integer conversions.
func durationForRoll(roll int, durations ...uint8) (duration uint8, err error) {
	if roll < 0 || roll >= len(durations) {
		err = fmt.Errorf("duration roll %d is outside [0, %d)", roll, len(durations))
		return
	}

	duration = durations[roll]
	return
}
