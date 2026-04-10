package authjwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSignParseRoundTrip(t *testing.T) {
	t.Parallel()
	secret := []byte("test-secret-key-for-jwt-unit-tests-32b")
	uid := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	tok, err := Sign(secret, uid, "a@b.com", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(secret, tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != uid || c.Email != "a@b.com" {
		t.Fatalf("claims mismatch: %+v", c)
	}
}
