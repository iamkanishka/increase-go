package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDomainRoundTripsAcrossManyResources(t *testing.T) {
	// Sanity-check that nullable/optional field pointer semantics and
	// json tags behave correctly across a representative sample of
	// resources beyond Accounts/ACHTransfers.
	var card Card
	raw := `{"id":"card_1","billing_address":null,"description":null,"digital_wallet":null,"entity_id":"entity_1","expiration_month":12,"expiration_year":2030,"last4":"1234","status":"active","type":"card"}`
	if err := json.Unmarshal([]byte(raw), &card); err != nil {
		t.Fatalf("Card unmarshal: %v", err)
	}
	if card.Description != nil {
		t.Fatalf("expected nil Description, got %v", *card.Description)
	}
	if card.Status != CardStatusActive {
		t.Fatalf("got status %v", card.Status)
	}

	at := time.Now().UTC().Truncate(time.Second)
	params := CardListParams{CreatedAt: &CardListParamsCreatedAt{After: &at}}
	b, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal CardListParams: %v", err)
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if _, ok := m["created_at"]; !ok {
		t.Fatalf("expected created_at key present, got %s", b)
	}

	empty := CardListParams{}
	b2, _ := json.Marshal(empty)
	var m2 map[string]any
	_ = json.Unmarshal(b2, &m2)
	if len(m2) != 0 {
		t.Fatalf("expected empty params to marshal to no keys, got %s", b2)
	}
}
