package twofactor

import "time"

// Code returns the app code of secret at t, for tests.
func Code(secret string, t time.Time) string {
	key, err := b32.DecodeString(secret)
	if err != nil {
		panic(err)
	}
	return code(key, step(t))
}
