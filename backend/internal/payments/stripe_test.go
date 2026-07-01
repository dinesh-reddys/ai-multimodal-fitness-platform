package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func TestVerifyStripeSignature(t *testing.T) {
	payload := []byte(`{"id":"evt_test","type":"checkout.session.completed"}`)
	secret := "whsec_test"
	timestamp := time.Now().Unix()
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", timestamp, payload)))
	signature := hex.EncodeToString(mac.Sum(nil))
	header := fmt.Sprintf("t=%d,v1=%s", timestamp, signature)

	if err := VerifyStripeSignature(payload, header, secret, 5*time.Minute); err != nil {
		t.Fatalf("expected valid signature, got %v", err)
	}
}

func TestVerifyStripeSignatureRejectsMismatch(t *testing.T) {
	payload := []byte(`{"id":"evt_test"}`)
	header := fmt.Sprintf("t=%d,v1=bad", time.Now().Unix())

	if err := VerifyStripeSignature(payload, header, "whsec_test", 5*time.Minute); err == nil {
		t.Fatal("expected invalid signature error")
	}
}
