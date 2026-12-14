package security

import "golang.org/x/crypto/bcrypt"

const MaxPasswordBytes = 72

func Hash(text string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(text),
		bcrypt.DefaultCost,
	)
	return string(hash), err
}

func VerifyHash(text string, hash string) bool {
	if len(text) > MaxPasswordBytes {
		return false
	}
	return bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(text),
	) == nil
}
