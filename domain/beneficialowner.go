// This file models Increase API resources and requests for the
// BeneficialOwnerService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// EntityBeneficialOwner beneficial owners are the individuals who control or
// own 25% or more of a
// `corporation` entity. Beneficial owners are always people, and never
// organizations. Generally, you will need to submit between 1 and 5 beneficial
// owners for every `corporation` entity. You should update and archive
// beneficial
// owners for a corporation entity as their details change.
type EntityBeneficialOwner struct {
	// The identifier of this beneficial owner.
	ID string `json:"id"`
	// This person's role or title within the entity.
	CompanyTitle *string `json:"company_title"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Beneficial Owner was created.
	CreatedAt time.Time `json:"created_at"`
	// The identifier of the Entity to which this beneficial owner belongs.
	EntityID string `json:"entity_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Personal details for the beneficial owner.
	Individual EntityBeneficialOwnerIndividual `json:"individual"`
	// Why this person is considered a beneficial owner of the entity.
	Prongs []EntityBeneficialOwnerProng `json:"prongs"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `entity_beneficial_owner`.
	Type EntityBeneficialOwnerType `json:"type"`
}

// EntityBeneficialOwnerIndividual personal details for the beneficial owner.
type EntityBeneficialOwnerIndividual struct {
	// The person's address.
	Address EntityBeneficialOwnerIndividualAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification *EntityBeneficialOwnerIndividualIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityBeneficialOwnerIndividualAddress the person's address.
type EntityBeneficialOwnerIndividualAddress struct {
	// The city, district, town, or village of the address.
	City *string `json:"city"`
	// The two-letter ISO 3166-1 alpha-2 code for the country of the address.
	Country string `json:"country"`
	// The first line of the address.
	Line1 string `json:"line1"`
	// The second line of the address.
	Line2 *string `json:"line2"`
	// The two-letter United States Postal Service (USPS) abbreviation for the US
	// state, province, or region of the address.
	State *string `json:"state"`
	// The ZIP or postal code of the address.
	Zip *string `json:"zip"`
}

// EntityBeneficialOwnerIndividualIdentification A means of verifying the
// person's identity.
type EntityBeneficialOwnerIndividualIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityBeneficialOwnerIndividualIdentificationMethod `json:"method"`
	// The last 4 digits of the identification number that can be used to verify
	// the
	// individual's identity.
	NumberLast4 string `json:"number_last4"`
}

// BeneficialOwnerCreateParams models an Increase API object.
type BeneficialOwnerCreateParams struct {
	// The identifier of the Entity to associate with the new Beneficial Owner.
	// Only
	// `corporation` entities have beneficial owners.
	EntityID string `json:"entity_id"`
	// Personal details for the beneficial owner.
	Individual BeneficialOwnerCreateParamsIndividual `json:"individual"`
	// Why this person is considered a beneficial owner of the entity. At least one
	// option is required, if a person is both a control person and owner, submit
	// an
	// array containing both.
	Prongs []BeneficialOwnerCreateParamsProng `json:"prongs"`
	// This person's role or title within the entity.
	CompanyTitle *string `json:"company_title,omitempty"`
}

// BeneficialOwnerCreateParamsIndividual personal details for the beneficial
// owner.
type BeneficialOwnerCreateParamsIndividual struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address BeneficialOwnerCreateParamsIndividualAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification BeneficialOwnerCreateParamsIndividualIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
	// The identification method for an individual can only be a passport, driver's
	// license, or other document if you've confirmed the individual does not have
	// a US
	// tax id (either a Social Security Number or Individual Taxpayer
	// Identification
	// Number).
	ConfirmedNoUsTaxID *bool `json:"confirmed_no_us_tax_id,omitempty"`
}

// BeneficialOwnerCreateParamsIndividualAddress the individual's physical
// address. Mail receiving locations like PO Boxes and
// PMB's are disallowed.
type BeneficialOwnerCreateParamsIndividualAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The two-letter ISO 3166-1 alpha-2 code for the country of the address.
	Country string `json:"country"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
	// The two-letter United States Postal Service (USPS) abbreviation for the US
	// state, province, or region of the address. Required in certain countries.
	State *string `json:"state,omitempty"`
	// The ZIP or postal code of the address. Required in certain countries.
	Zip *string `json:"zip,omitempty"`
}

// BeneficialOwnerCreateParamsIndividualIdentification A means of verifying the
// person's identity.
type BeneficialOwnerCreateParamsIndividualIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method BeneficialOwnerCreateParamsIndividualIdentificationMethod `json:"method"`
	// An identification number that can be used to verify the individual's
	// identity,
	// such as a social security number. For Social Security Numbers and Individual
	// Taxpayer Identification Numbers, submit nine digits with no dashes or other
	// separators. When testing in sandbox, use one of our
	// [sandbox test
	// values](https://increase.com/documentation/sandbox-test-values).
	Number string `json:"number"`
	// Information about the United States driver's license used for
	// identification.
	// Required if `method` is equal to `drivers_license`.
	DriversLicense *BeneficialOwnerCreateParamsIndividualIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *BeneficialOwnerCreateParamsIndividualIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *BeneficialOwnerCreateParamsIndividualIdentificationPassport `json:"passport,omitempty"`
}

// BeneficialOwnerCreateParamsIndividualIdentificationDriversLicense information
// about the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type BeneficialOwnerCreateParamsIndividualIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// BeneficialOwnerCreateParamsIndividualIdentificationOther information about
// the identification document provided. Required if `method` is
// equal to `other`.
type BeneficialOwnerCreateParamsIndividualIdentificationOther struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// A description of the document submitted.
	Description string `json:"description"`
	// The identifier of the File containing the front of the document.
	FileID string `json:"file_id"`
	// The identifier of the File containing the back of the document. Not every
	// document has a reverse side.
	BackFileID *string `json:"back_file_id,omitempty"`
	// The document's expiration date in YYYY-MM-DD format.
	ExpirationDate *time.Time `json:"expiration_date,omitempty"`
}

// BeneficialOwnerCreateParamsIndividualIdentificationPassport information
// about the passport used for identification. Required if `method` is
// equal to `passport`.
type BeneficialOwnerCreateParamsIndividualIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// BeneficialOwnerUpdateParams models an Increase API object.
type BeneficialOwnerUpdateParams struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address *BeneficialOwnerUpdateParamsAddress `json:"address,omitempty"`
	// The identification method for an individual can only be a passport, driver's
	// license, or other document if you've confirmed the individual does not have
	// a US
	// tax id (either a Social Security Number or Individual Taxpayer
	// Identification
	// Number).
	ConfirmedNoUsTaxID *bool `json:"confirmed_no_us_tax_id,omitempty"`
	// A means of verifying the person's identity.
	Identification *BeneficialOwnerUpdateParamsIdentification `json:"identification,omitempty"`
	// The individual's legal name.
	Name *string `json:"name,omitempty"`
	// Why this person is considered a beneficial owner of the entity. At least one
	// option is required, if a person is both a control person and owner, submit
	// an
	// array containing both. Providing this replaces the beneficial owner's
	// current
	// prongs.
	Prongs []BeneficialOwnerUpdateParamsProng `json:"prongs,omitempty"`
}

// BeneficialOwnerUpdateParamsAddress the individual's physical address. Mail
// receiving locations like PO Boxes and
// PMB's are disallowed.
type BeneficialOwnerUpdateParamsAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The two-letter ISO 3166-1 alpha-2 code for the country of the address.
	Country string `json:"country"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
	// The two-letter United States Postal Service (USPS) abbreviation for the US
	// state, province, or region of the address. Required in certain countries.
	State *string `json:"state,omitempty"`
	// The ZIP or postal code of the address. Required in certain countries.
	Zip *string `json:"zip,omitempty"`
}

// BeneficialOwnerUpdateParamsIdentification A means of verifying the person's
// identity.
type BeneficialOwnerUpdateParamsIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method BeneficialOwnerUpdateParamsIdentificationMethod `json:"method"`
	// An identification number that can be used to verify the individual's
	// identity,
	// such as a social security number. For Social Security Numbers and Individual
	// Taxpayer Identification Numbers, submit nine digits with no dashes or other
	// separators. When testing in sandbox, use one of our
	// [sandbox test
	// values](https://increase.com/documentation/sandbox-test-values).
	Number string `json:"number"`
	// Information about the United States driver's license used for
	// identification.
	// Required if `method` is equal to `drivers_license`.
	DriversLicense *BeneficialOwnerUpdateParamsIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *BeneficialOwnerUpdateParamsIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *BeneficialOwnerUpdateParamsIdentificationPassport `json:"passport,omitempty"`
}

// BeneficialOwnerUpdateParamsIdentificationDriversLicense information about
// the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type BeneficialOwnerUpdateParamsIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// BeneficialOwnerUpdateParamsIdentificationOther information about the
// identification document provided. Required if `method` is
// equal to `other`.
type BeneficialOwnerUpdateParamsIdentificationOther struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// A description of the document submitted.
	Description string `json:"description"`
	// The identifier of the File containing the front of the document.
	FileID string `json:"file_id"`
	// The identifier of the File containing the back of the document. Not every
	// document has a reverse side.
	BackFileID *string `json:"back_file_id,omitempty"`
	// The document's expiration date in YYYY-MM-DD format.
	ExpirationDate *time.Time `json:"expiration_date,omitempty"`
}

// BeneficialOwnerUpdateParamsIdentificationPassport information about the
// passport used for identification. Required if `method` is
// equal to `passport`.
type BeneficialOwnerUpdateParamsIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// BeneficialOwnerListParams models an Increase API object.
type BeneficialOwnerListParams struct {
	// The identifier of the Entity to list beneficial owners for. Only
	// `corporation`
	// entities have beneficial owners.
	EntityID string `json:"entity_id"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// EntityBeneficialOwnerIndividualIdentificationMethod A method that can be
// used to verify the individual's identity.
type EntityBeneficialOwnerIndividualIdentificationMethod string

const (
	EntityBeneficialOwnerIndividualIdentificationMethodSocialSecurityNumber                   EntityBeneficialOwnerIndividualIdentificationMethod = "social_security_number"
	EntityBeneficialOwnerIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber EntityBeneficialOwnerIndividualIdentificationMethod = "individual_taxpayer_identification_number"
	EntityBeneficialOwnerIndividualIdentificationMethodPassport                               EntityBeneficialOwnerIndividualIdentificationMethod = "passport"
	EntityBeneficialOwnerIndividualIdentificationMethodDriversLicense                         EntityBeneficialOwnerIndividualIdentificationMethod = "drivers_license"
	EntityBeneficialOwnerIndividualIdentificationMethodOther                                  EntityBeneficialOwnerIndividualIdentificationMethod = "other"
)

// IsKnown reports whether EntityBeneficialOwnerIndividualIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityBeneficialOwnerIndividualIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityBeneficialOwnerIndividualIdentificationMethodSocialSecurityNumber, EntityBeneficialOwnerIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityBeneficialOwnerIndividualIdentificationMethodPassport, EntityBeneficialOwnerIndividualIdentificationMethodDriversLicense, EntityBeneficialOwnerIndividualIdentificationMethodOther:
		return true
	}
	return false
}

// EntityBeneficialOwnerProng models an Increase API object.
type EntityBeneficialOwnerProng string

const (
	EntityBeneficialOwnerProngOwnership EntityBeneficialOwnerProng = "ownership"
	EntityBeneficialOwnerProngControl   EntityBeneficialOwnerProng = "control"
)

// IsKnown reports whether EntityBeneficialOwnerProng is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityBeneficialOwnerProng) IsKnown() bool {
	switch r {
	case EntityBeneficialOwnerProngOwnership, EntityBeneficialOwnerProngControl:
		return true
	}
	return false
}

// EntityBeneficialOwnerType A constant representing the object's type. For
// this resource it will always be
// `entity_beneficial_owner`.
type EntityBeneficialOwnerType string

const (
	EntityBeneficialOwnerTypeEntityBeneficialOwner EntityBeneficialOwnerType = "entity_beneficial_owner"
)

// IsKnown reports whether EntityBeneficialOwnerType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityBeneficialOwnerType) IsKnown() bool {
	return r == EntityBeneficialOwnerTypeEntityBeneficialOwner
}

// BeneficialOwnerCreateParamsIndividualIdentificationMethod A method that can
// be used to verify the individual's identity.
type BeneficialOwnerCreateParamsIndividualIdentificationMethod string

const (
	BeneficialOwnerCreateParamsIndividualIdentificationMethodSocialSecurityNumber                   BeneficialOwnerCreateParamsIndividualIdentificationMethod = "social_security_number"
	BeneficialOwnerCreateParamsIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber BeneficialOwnerCreateParamsIndividualIdentificationMethod = "individual_taxpayer_identification_number"
	BeneficialOwnerCreateParamsIndividualIdentificationMethodPassport                               BeneficialOwnerCreateParamsIndividualIdentificationMethod = "passport"
	BeneficialOwnerCreateParamsIndividualIdentificationMethodDriversLicense                         BeneficialOwnerCreateParamsIndividualIdentificationMethod = "drivers_license"
	BeneficialOwnerCreateParamsIndividualIdentificationMethodOther                                  BeneficialOwnerCreateParamsIndividualIdentificationMethod = "other"
)

// IsKnown reports whether BeneficialOwnerCreateParamsIndividualIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r BeneficialOwnerCreateParamsIndividualIdentificationMethod) IsKnown() bool {
	switch r {
	case BeneficialOwnerCreateParamsIndividualIdentificationMethodSocialSecurityNumber, BeneficialOwnerCreateParamsIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber, BeneficialOwnerCreateParamsIndividualIdentificationMethodPassport, BeneficialOwnerCreateParamsIndividualIdentificationMethodDriversLicense, BeneficialOwnerCreateParamsIndividualIdentificationMethodOther:
		return true
	}
	return false
}

// BeneficialOwnerCreateParamsProng models an Increase API object.
type BeneficialOwnerCreateParamsProng string

const (
	BeneficialOwnerCreateParamsProngOwnership BeneficialOwnerCreateParamsProng = "ownership"
	BeneficialOwnerCreateParamsProngControl   BeneficialOwnerCreateParamsProng = "control"
)

// IsKnown reports whether BeneficialOwnerCreateParamsProng is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r BeneficialOwnerCreateParamsProng) IsKnown() bool {
	switch r {
	case BeneficialOwnerCreateParamsProngOwnership, BeneficialOwnerCreateParamsProngControl:
		return true
	}
	return false
}

// BeneficialOwnerUpdateParamsIdentificationMethod A method that can be used to
// verify the individual's identity.
type BeneficialOwnerUpdateParamsIdentificationMethod string

const (
	BeneficialOwnerUpdateParamsIdentificationMethodSocialSecurityNumber                   BeneficialOwnerUpdateParamsIdentificationMethod = "social_security_number"
	BeneficialOwnerUpdateParamsIdentificationMethodIndividualTaxpayerIdentificationNumber BeneficialOwnerUpdateParamsIdentificationMethod = "individual_taxpayer_identification_number"
	BeneficialOwnerUpdateParamsIdentificationMethodPassport                               BeneficialOwnerUpdateParamsIdentificationMethod = "passport"
	BeneficialOwnerUpdateParamsIdentificationMethodDriversLicense                         BeneficialOwnerUpdateParamsIdentificationMethod = "drivers_license"
	BeneficialOwnerUpdateParamsIdentificationMethodOther                                  BeneficialOwnerUpdateParamsIdentificationMethod = "other"
)

// IsKnown reports whether BeneficialOwnerUpdateParamsIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r BeneficialOwnerUpdateParamsIdentificationMethod) IsKnown() bool {
	switch r {
	case BeneficialOwnerUpdateParamsIdentificationMethodSocialSecurityNumber, BeneficialOwnerUpdateParamsIdentificationMethodIndividualTaxpayerIdentificationNumber, BeneficialOwnerUpdateParamsIdentificationMethodPassport, BeneficialOwnerUpdateParamsIdentificationMethodDriversLicense, BeneficialOwnerUpdateParamsIdentificationMethodOther:
		return true
	}
	return false
}

// BeneficialOwnerUpdateParamsProng models an Increase API object.
type BeneficialOwnerUpdateParamsProng string

const (
	BeneficialOwnerUpdateParamsProngOwnership BeneficialOwnerUpdateParamsProng = "ownership"
	BeneficialOwnerUpdateParamsProngControl   BeneficialOwnerUpdateParamsProng = "control"
)

// IsKnown reports whether BeneficialOwnerUpdateParamsProng is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r BeneficialOwnerUpdateParamsProng) IsKnown() bool {
	switch r {
	case BeneficialOwnerUpdateParamsProngOwnership, BeneficialOwnerUpdateParamsProngControl:
		return true
	}
	return false
}
