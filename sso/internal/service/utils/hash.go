package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// GetHashFromSumStrs - получение hash из последовательно проссумированных строк
func HashOfStings(strs ...string) (string, error) {
	if len(strs) <= 0 {
		return "", errors.New("не передано ни одной строки")
	}
	var fingerprint string
	for _, value := range strs {
		fingerprint += value
	}
	resFingerprint := sha256.Sum256([]byte(fingerprint))

	return hex.EncodeToString(resFingerprint[:]), nil
}
