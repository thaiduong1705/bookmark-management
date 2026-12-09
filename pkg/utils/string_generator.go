package utils

import (
	"crypto/rand"
	"math/big"
)

// StringGenerator generates random strings.
type StringGenerator interface {
	// Generate returns a random alphanumeric string of the given length.
	Generate(length int) (string, error)
	// EncodeBase62 converts n to its base62 representation using the alphabet 0-9a-zA-Z.
	EncodeBase62(n uint64) string
}

type stringGenerator struct{}

// NewStringGenerator creates a StringGenerator that uses a cryptographically secure random source.
func NewStringGenerator() StringGenerator {
	return &stringGenerator{}
}

// Generate returns a cryptographically random alphanumeric string.
func (g *stringGenerator) Generate(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)

	for i := range result {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		result[i] = charset[num.Int64()]
	}

	return string(result), nil
}

const base62Charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// EncodeBase62 converts n to its base62 representation using the alphabet 0-9a-zA-Z.
func (g *stringGenerator) EncodeBase62(n uint64) string {
	if n == 0 {
		return string(base62Charset[0])
	}

	var buf [11]byte // a uint64 needs at most 11 base62 digits
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = base62Charset[n%62]
		n /= 62
	}

	return string(buf[i:])
}
