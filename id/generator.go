package id

import (
	"crypto/rand"
	"math/big"
)

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const codeLength = 7

func Base62() (string, error) {
	out := make([]byte, codeLength)
	base62Size := big.NewInt(int64(len(base62Chars)))

	for i := range out {
		ci, err := rand.Int(rand.Reader, base62Size)
		if err != nil {
			return "", err
		}
		out[i] = base62Chars[ci.Int64()]
	}

	return string(out), nil
}
