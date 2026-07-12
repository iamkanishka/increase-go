// This file models Increase API resources and requests for the
// SimulationInboundMailItemService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationInboundMailItemCreateParams models an Increase API object.
type SimulationInboundMailItemCreateParams struct {
	// The amount of the check to be simulated, in cents.
	Amount int64 `json:"amount"`
	// The file containing the PDF contents. If not present, a default check image
	// file
	// will be used.
	ContentsFileID *string `json:"contents_file_id,omitempty"`
	// The identifier of the Lockbox Address to simulate inbound mail to. Exactly
	// one
	// lockbox identifier parameter must be provided.
	LockboxAddressID *string `json:"lockbox_address_id,omitempty"`
	// The identifier of the Lockbox Recipient to simulate inbound mail to. Exactly
	// one
	// lockbox identifier parameter must be provided.
	LockboxRecipientID *string `json:"lockbox_recipient_id,omitempty"`
}
