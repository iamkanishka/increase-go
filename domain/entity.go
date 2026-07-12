// This file models Increase API resources and requests for the
// EntityService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Entity entities are the legal entities that own accounts. They can be
// people,
// corporations, joint accounts, trusts, or government authorities. To learn
// more,
// see [Entities](/documentation/entities).
type Entity struct {
	// The entity's identifier.
	ID string `json:"id"`
	// Details of the corporation entity. Will be present if `structure` is equal
	// to
	// `corporation`.
	Corporation *EntityCorporation `json:"corporation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Entity
	// was created.
	CreatedAt time.Time `json:"created_at"`
	// The identifier of the Entity Onboarding Session that was used to create this
	// Entity, if any.
	CreatingEntityOnboardingSessionID *string `json:"creating_entity_onboarding_session_id"`
	// The entity's description for display purposes.
	Description *string `json:"description"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Entity's details were most recently confirmed.
	DetailsConfirmedAt *time.Time `json:"details_confirmed_at"`
	// Details of the government authority entity. Will be present if `structure`
	// is
	// equal to `government_authority`.
	GovernmentAuthority *EntityGovernmentAuthority `json:"government_authority"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Details of the joint entity. Will be present if `structure` is equal to
	// `joint`.
	Joint *EntityJoint `json:"joint"`
	// Details of the natural person entity. Will be present if `structure` is
	// equal to
	// `natural_person`.
	NaturalPerson *EntityNaturalPerson `json:"natural_person"`
	// An assessment of the entity’s potential risk of involvement in financial
	// crimes,
	// such as money laundering.
	RiskRating *EntityRiskRating `json:"risk_rating"`
	// The status of the entity.
	Status EntityStatus `json:"status"`
	// The entity's legal structure.
	Structure EntityStructure `json:"structure"`
	// Additional documentation associated with the entity. This is limited to the
	// first 10 documents for an entity. If an entity has more than 10 documents,
	// use
	// the GET /entity_supplemental_documents list endpoint to retrieve them.
	SupplementalDocuments []EntitySupplementalDocument `json:"supplemental_documents"`
	// The terms that the Entity agreed to. Not all programs are required to submit
	// this data.
	TermsAgreements []EntityTermsAgreement `json:"terms_agreements"`
	// If you are using a third-party service for identity verification, you can
	// use
	// this field to associate this Entity with the identifier that represents them
	// in
	// that service.
	ThirdPartyVerification *EntityThirdPartyVerification `json:"third_party_verification"`
	// Details of the trust entity. Will be present if `structure` is equal to
	// `trust`.
	Trust *EntityTrust `json:"trust"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `entity`.
	Type EntityType `json:"type"`
	// The validation results for the entity. Learn more about
	// [validations](/documentation/entity-validation).
	Validation *EntityValidation `json:"validation"`
}

// EntityCorporation details of the corporation entity. Will be present if
// `structure` is equal to
// `corporation`.
type EntityCorporation struct {
	// The corporation's address.
	Address EntityCorporationAddress `json:"address"`
	// The identifying details of anyone controlling or owning 25% or more of the
	// corporation.
	BeneficialOwners []EntityCorporationBeneficialOwner `json:"beneficial_owners"`
	// If the entity is exempt from the requirement to submit beneficial owners,
	// the
	// justification for the exemption.
	BeneficialOwnershipExemptionReason *EntityCorporationBeneficialOwnershipExemptionReason `json:"beneficial_ownership_exemption_reason"`
	// An email address for the business.
	Email *string `json:"email"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// corporation's state of incorporation.
	IncorporationState *string `json:"incorporation_state"`
	// The numeric North American Industry Classification System (NAICS) code
	// submitted
	// for the corporation.
	IndustryCode *string `json:"industry_code"`
	// The legal identifier of the corporation, like an Employer Identification
	// Number
	// (EIN).
	LegalIdentifier *EntityCorporationLegalIdentifier `json:"legal_identifier"`
	// The legal name of the corporation.
	Name string `json:"name"`
	// The website of the corporation.
	Website *string `json:"website"`
}

// EntityCorporationAddress the corporation's address.
type EntityCorporationAddress struct {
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

// EntityCorporationBeneficialOwner models an Increase API object.
type EntityCorporationBeneficialOwner struct {
	// The identifier of this beneficial owner.
	ID string `json:"id"`
	// This person's role or title within the entity.
	CompanyTitle *string `json:"company_title"`
	// Personal details for the beneficial owner.
	Individual EntityCorporationBeneficialOwnersIndividual `json:"individual"`
	// Why this person is considered a beneficial owner of the entity.
	Prongs []EntityCorporationBeneficialOwnersProng `json:"prongs"`
}

// EntityCorporationBeneficialOwnersIndividual personal details for the
// beneficial owner.
type EntityCorporationBeneficialOwnersIndividual struct {
	// The person's address.
	Address EntityCorporationBeneficialOwnersIndividualAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification *EntityCorporationBeneficialOwnersIndividualIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityCorporationBeneficialOwnersIndividualAddress the person's address.
type EntityCorporationBeneficialOwnersIndividualAddress struct {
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

// EntityCorporationBeneficialOwnersIndividualIdentification A means of
// verifying the person's identity.
type EntityCorporationBeneficialOwnersIndividualIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityCorporationBeneficialOwnersIndividualIdentificationMethod `json:"method"`
	// The last 4 digits of the identification number that can be used to verify
	// the
	// individual's identity.
	NumberLast4 string `json:"number_last4"`
}

// EntityCorporationLegalIdentifier the legal identifier of the corporation,
// like an Employer Identification Number
// (EIN).
type EntityCorporationLegalIdentifier struct {
	// The category of the legal identifier.
	Category EntityCorporationLegalIdentifierCategory `json:"category"`
	// The legal identifier itself.
	Value string `json:"value"`
}

// EntityGovernmentAuthority details of the government authority entity. Will
// be present if `structure` is
// equal to `government_authority`.
type EntityGovernmentAuthority struct {
	// The government authority's address.
	Address EntityGovernmentAuthorityAddress `json:"address"`
	// The identifying details of authorized persons of the government authority.
	AuthorizedPersons []EntityGovernmentAuthorityAuthorizedPerson `json:"authorized_persons"`
	// The category of the government authority.
	Category EntityGovernmentAuthorityCategory `json:"category"`
	// The government authority's name.
	Name string `json:"name"`
	// The Employer Identification Number (EIN) of the government authority.
	TaxIdentifier *string `json:"tax_identifier"`
	// The government authority's website.
	Website *string `json:"website"`
}

// EntityGovernmentAuthorityAddress the government authority's address.
type EntityGovernmentAuthorityAddress struct {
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

// EntityGovernmentAuthorityAuthorizedPerson models an Increase API object.
type EntityGovernmentAuthorityAuthorizedPerson struct {
	// The identifier of this authorized person.
	AuthorizedPersonID string `json:"authorized_person_id"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityJoint details of the joint entity. Will be present if `structure` is
// equal to `joint`.
type EntityJoint struct {
	// The two individuals that share control of the entity.
	Individuals []EntityJointIndividual `json:"individuals"`
	// The entity's name.
	Name string `json:"name"`
}

// EntityJointIndividual models an Increase API object.
type EntityJointIndividual struct {
	// The person's address.
	Address EntityJointIndividualsAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification *EntityJointIndividualsIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityJointIndividualsAddress the person's address.
type EntityJointIndividualsAddress struct {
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

// EntityJointIndividualsIdentification A means of verifying the person's
// identity.
type EntityJointIndividualsIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityJointIndividualsIdentificationMethod `json:"method"`
	// The last 4 digits of the identification number that can be used to verify
	// the
	// individual's identity.
	NumberLast4 string `json:"number_last4"`
}

// EntityNaturalPerson details of the natural person entity. Will be present if
// `structure` is equal to
// `natural_person`.
type EntityNaturalPerson struct {
	// The person's address.
	Address EntityNaturalPersonAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification *EntityNaturalPersonIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityNaturalPersonAddress the person's address.
type EntityNaturalPersonAddress struct {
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

// EntityNaturalPersonIdentification A means of verifying the person's
// identity.
type EntityNaturalPersonIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityNaturalPersonIdentificationMethod `json:"method"`
	// The last 4 digits of the identification number that can be used to verify
	// the
	// individual's identity.
	NumberLast4 string `json:"number_last4"`
}

// EntityRiskRating an assessment of the entity’s potential risk of involvement
// in financial crimes,
// such as money laundering.
type EntityRiskRating struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// risk
	// rating was performed.
	RatedAt time.Time `json:"rated_at"`
	// The rating given to this entity.
	Rating EntityRiskRatingRating `json:"rating"`
}

// EntityTermsAgreement models an Increase API object.
type EntityTermsAgreement struct {
	// The timestamp of when the Entity agreed to the terms.
	AgreedAt time.Time `json:"agreed_at"`
	// The IP address the Entity accessed reviewed the terms from.
	IPAddress string `json:"ip_address"`
	// The URL of the terms agreement. This link will be provided by your bank
	// partner.
	TermsURL string `json:"terms_url"`
}

// EntityThirdPartyVerification if you are using a third-party service for
// identity verification, you can use
// this field to associate this Entity with the identifier that represents them
// in
// that service.
type EntityThirdPartyVerification struct {
	// The reference identifier for the third party verification.
	Reference string `json:"reference"`
	// The vendor that was used to perform the verification.
	Vendor EntityThirdPartyVerificationVendor `json:"vendor"`
}

// EntityTrust details of the trust entity. Will be present if `structure` is
// equal to `trust`.
type EntityTrust struct {
	// The trust's address.
	Address EntityTrustAddress `json:"address"`
	// Whether the trust is `revocable` or `irrevocable`.
	Category EntityTrustCategory `json:"category"`
	// The ID for the File containing the formation document of the trust.
	FormationDocumentFileID *string `json:"formation_document_file_id"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state in
	// which the trust was formed.
	FormationState *string `json:"formation_state"`
	// The grantor of the trust. Will be present if the `category` is `revocable`.
	Grantor *EntityTrustGrantor `json:"grantor"`
	// The trust's name.
	Name string `json:"name"`
	// The Employer Identification Number (EIN) of the trust itself.
	TaxIdentifier *string `json:"tax_identifier"`
	// The trustees of the trust.
	Trustees []EntityTrustTrustee `json:"trustees"`
}

// EntityTrustAddress the trust's address.
type EntityTrustAddress struct {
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

// EntityTrustGrantor the grantor of the trust. Will be present if the
// `category` is `revocable`.
type EntityTrustGrantor struct {
	// The person's address.
	Address EntityTrustGrantorAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification *EntityTrustGrantorIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityTrustGrantorAddress the person's address.
type EntityTrustGrantorAddress struct {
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

// EntityTrustGrantorIdentification A means of verifying the person's identity.
type EntityTrustGrantorIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityTrustGrantorIdentificationMethod `json:"method"`
	// The last 4 digits of the identification number that can be used to verify
	// the
	// individual's identity.
	NumberLast4 string `json:"number_last4"`
}

// EntityTrustTrustee models an Increase API object.
type EntityTrustTrustee struct {
	// The individual trustee of the trust. Will be present if the trustee's
	// `structure` is equal to `individual`.
	Individual *EntityTrustTrusteesIndividual `json:"individual"`
	// The structure of the trustee. Will always be equal to `individual`.
	Structure EntityTrustTrusteesStructure `json:"structure"`
}

// EntityTrustTrusteesIndividual the individual trustee of the trust. Will be
// present if the trustee's
// `structure` is equal to `individual`.
type EntityTrustTrusteesIndividual struct {
	// The person's address.
	Address EntityTrustTrusteesIndividualAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification *EntityTrustTrusteesIndividualIdentification `json:"identification"`
	// The person's legal name.
	Name string `json:"name"`
}

// EntityTrustTrusteesIndividualAddress the person's address.
type EntityTrustTrusteesIndividualAddress struct {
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

// EntityTrustTrusteesIndividualIdentification A means of verifying the
// person's identity.
type EntityTrustTrusteesIndividualIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityTrustTrusteesIndividualIdentificationMethod `json:"method"`
	// The last 4 digits of the identification number that can be used to verify
	// the
	// individual's identity.
	NumberLast4 string `json:"number_last4"`
}

// EntityValidation the validation results for the entity. Learn more about
// [validations](/documentation/entity-validation).
type EntityValidation struct {
	// The list of issues that need to be addressed.
	Issues []EntityValidationIssue `json:"issues"`
	// The validation status for the entity. If the status is `invalid`, the
	// `issues`
	// array will be populated.
	Status EntityValidationStatus `json:"status"`
}

// EntityValidationIssue models an Increase API object.
type EntityValidationIssue struct {
	// Details when the issue is with a beneficial owner's address.
	BeneficialOwnerAddress *EntityValidationIssuesBeneficialOwnerAddress `json:"beneficial_owner_address"`
	// Details when the issue is with a beneficial owner's identity verification.
	BeneficialOwnerIdentity *EntityValidationIssuesBeneficialOwnerIdentity `json:"beneficial_owner_identity"`
	// The type of issue. We may add additional possible values for this enum over
	// time; your application should be able to handle such additions gracefully.
	Category EntityValidationIssuesCategory `json:"category"`
	// Details when the issue is with the entity's address.
	EntityAddress *EntityValidationIssuesEntityAddress `json:"entity_address"`
	// Details when the issue is with the entity's tax ID.
	EntityTaxIdentifier *EntityValidationIssuesEntityTaxIdentifier `json:"entity_tax_identifier"`
}

// EntityValidationIssuesBeneficialOwnerAddress details when the issue is with
// a beneficial owner's address.
type EntityValidationIssuesBeneficialOwnerAddress struct {
	// The ID of the beneficial owner.
	BeneficialOwnerID string `json:"beneficial_owner_id"`
	// The reason the address is invalid.
	Reason EntityValidationIssuesBeneficialOwnerAddressReason `json:"reason"`
}

// EntityValidationIssuesBeneficialOwnerIdentity details when the issue is with
// a beneficial owner's identity verification.
type EntityValidationIssuesBeneficialOwnerIdentity struct {
	// The ID of the beneficial owner.
	BeneficialOwnerID string `json:"beneficial_owner_id"`
}

// EntityValidationIssuesEntityAddress details when the issue is with the
// entity's address.
type EntityValidationIssuesEntityAddress struct {
	// The reason the address is invalid.
	Reason EntityValidationIssuesEntityAddressReason `json:"reason"`
}

// EntityValidationIssuesEntityTaxIdentifier details when the issue is with the
// entity's tax ID.
type EntityValidationIssuesEntityTaxIdentifier struct {
}

// EntityCreateParams models an Increase API object.
type EntityCreateParams struct {
	// The type of Entity to create.
	Structure EntityCreateParamsStructure `json:"structure"`
	// Details of the corporation entity to create. Required if `structure` is
	// equal to
	// `corporation`.
	Corporation *EntityCreateParamsCorporation `json:"corporation,omitempty"`
	// The description you choose to give the entity.
	Description *string `json:"description,omitempty"`
	// Details of the Government Authority entity to create. Required if
	// `structure` is
	// equal to `government_authority`.
	GovernmentAuthority *EntityCreateParamsGovernmentAuthority `json:"government_authority,omitempty"`
	// Details of the joint entity to create. Required if `structure` is equal to
	// `joint`.
	Joint *EntityCreateParamsJoint `json:"joint,omitempty"`
	// Details of the natural person entity to create. Required if `structure` is
	// equal
	// to `natural_person`. Natural people entities should be submitted with
	// `social_security_number` or `individual_taxpayer_identification_number`
	// identification methods.
	NaturalPerson *EntityCreateParamsNaturalPerson `json:"natural_person,omitempty"`
	// An assessment of the entity's potential risk of involvement in financial
	// crimes,
	// such as money laundering.
	RiskRating *EntityCreateParamsRiskRating `json:"risk_rating,omitempty"`
	// Additional documentation associated with the entity.
	SupplementalDocuments []EntityCreateParamsSupplementalDocument `json:"supplemental_documents,omitempty"`
	// The terms that the Entity agreed to. Not all programs are required to submit
	// this data.
	TermsAgreements []EntityCreateParamsTermsAgreement `json:"terms_agreements,omitempty"`
	// If you are using a third-party service for identity verification, you can
	// use
	// this field to associate this Entity with the identifier that represents them
	// in
	// that service.
	ThirdPartyVerification *EntityCreateParamsThirdPartyVerification `json:"third_party_verification,omitempty"`
	// Details of the trust entity to create. Required if `structure` is equal to
	// `trust`.
	Trust *EntityCreateParamsTrust `json:"trust,omitempty"`
}

// EntityCreateParamsCorporation details of the corporation entity to create.
// Required if `structure` is equal to
// `corporation`.
type EntityCreateParamsCorporation struct {
	// The entity's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address EntityCreateParamsCorporationAddress `json:"address"`
	// The identifying details of one control person (`control`), like the CEO,
	// CFO, or
	// other executive, plus each person who owns 25% or more of the business
	// (`ownership`). At least one control person is required, and frequently, the
	// `control` person is also `ownership`. In some cases, there are no
	// individuals
	// who own 25% or more of the business. In that case, you should submit a
	// single
	// `control` person.
	BeneficialOwners []EntityCreateParamsCorporationBeneficialOwner `json:"beneficial_owners"`
	// The legal identifier of the corporation. This is usually the Employer
	// Identification Number (EIN). This replaces the deprecated `tax_identifier`
	// field.
	LegalIdentifier EntityCreateParamsCorporationLegalIdentifier `json:"legal_identifier"`
	// The legal name of the corporation.
	Name string `json:"name"`
	// If the entity is exempt from the requirement to submit beneficial owners,
	// provide the justification. If a reason is provided, you do not need to
	// submit a
	// list of beneficial owners.
	BeneficialOwnershipExemptionReason *EntityCreateParamsCorporationBeneficialOwnershipExemptionReason `json:"beneficial_ownership_exemption_reason,omitempty"`
	// An email address for the business. Not every program requires an email for
	// submitted Entities.
	Email *string `json:"email,omitempty"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// corporation's state of incorporation.
	IncorporationState *string `json:"incorporation_state,omitempty"`
	// The North American Industry Classification System (NAICS) code for the
	// corporation's primary line of business. This is a number, like `5132` for
	// `Software Publishers`. A full list of classification codes is available
	// [here](https://increase.com/documentation/data-dictionary#north-american-industry-classification-system-codes).
	IndustryCode *string `json:"industry_code,omitempty"`
	// A website for the business. Not every program requires a website for
	// submitted
	// Entities.
	Website *string `json:"website,omitempty"`
}

// EntityCreateParamsCorporationAddress the entity's physical address. Mail
// receiving locations like PO Boxes and PMB's
// are disallowed.
type EntityCreateParamsCorporationAddress struct {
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

// EntityCreateParamsCorporationBeneficialOwner models an Increase API object.
type EntityCreateParamsCorporationBeneficialOwner struct {
	// Personal details for the beneficial owner.
	Individual EntityCreateParamsCorporationBeneficialOwnersIndividual `json:"individual"`
	// Why this person is considered a beneficial owner of the entity. At least one
	// option is required, if a person is both a control person and owner, submit
	// an
	// array containing both.
	Prongs []EntityCreateParamsCorporationBeneficialOwnersProng `json:"prongs"`
	// This person's role or title within the entity.
	CompanyTitle *string `json:"company_title,omitempty"`
}

// EntityCreateParamsCorporationBeneficialOwnersIndividual personal details for
// the beneficial owner.
type EntityCreateParamsCorporationBeneficialOwnersIndividual struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address EntityCreateParamsCorporationBeneficialOwnersIndividualAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification EntityCreateParamsCorporationBeneficialOwnersIndividualIdentification `json:"identification"`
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

// EntityCreateParamsCorporationBeneficialOwnersIndividualAddress the
// individual's physical address. Mail receiving locations like PO Boxes and
// PMB's are disallowed.
type EntityCreateParamsCorporationBeneficialOwnersIndividualAddress struct {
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

// EntityCreateParamsCorporationBeneficialOwnersIndividualIdentification A
// means of verifying the person's identity.
type EntityCreateParamsCorporationBeneficialOwnersIndividualIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod `json:"method"`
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
	DriversLicense *EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationPassport `json:"passport,omitempty"`
}

// EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationDriversLicense information
// about the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationOther information
// about the identification document provided. Required if `method` is
// equal to `other`.
type EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationOther struct {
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

// EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationPassport information
// about the passport used for identification. Required if `method` is
// equal to `passport`.
type EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// EntityCreateParamsCorporationLegalIdentifier the legal identifier of the
// corporation. This is usually the Employer
// Identification Number (EIN). This replaces the deprecated `tax_identifier`
// field.
type EntityCreateParamsCorporationLegalIdentifier struct {
	// The legal identifier itself. For US Employer Identification Numbers, submit
	// nine
	// digits with no dashes or other separators. When testing in sandbox, use one
	// of
	// our
	// [sandbox test
	// values](https://increase.com/documentation/sandbox-test-values).
	Value string `json:"value"`
	// The category of the legal identifier. If not provided, the default is
	// `us_employer_identification_number`.
	Category *EntityCreateParamsCorporationLegalIdentifierCategory `json:"category,omitempty"`
}

// EntityCreateParamsGovernmentAuthority details of the Government Authority
// entity to create. Required if `structure` is
// equal to `government_authority`.
type EntityCreateParamsGovernmentAuthority struct {
	// The entity's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address EntityCreateParamsGovernmentAuthorityAddress `json:"address"`
	// The identifying details of authorized officials acting on the entity's
	// behalf.
	AuthorizedPersons []EntityCreateParamsGovernmentAuthorityAuthorizedPerson `json:"authorized_persons"`
	// The category of the government authority.
	Category EntityCreateParamsGovernmentAuthorityCategory `json:"category"`
	// The legal name of the government authority.
	Name string `json:"name"`
	// The Employer Identification Number (EIN) for the government authority.
	// Submit
	// nine digits with no dashes or other separators.
	TaxIdentifier string `json:"tax_identifier"`
	// A website for the government authority. Not every program requires a website
	// for
	// submitted Entities.
	Website *string `json:"website,omitempty"`
}

// EntityCreateParamsGovernmentAuthorityAddress the entity's physical address.
// Mail receiving locations like PO Boxes and PMB's
// are disallowed.
type EntityCreateParamsGovernmentAuthorityAddress struct {
	// The city of the address.
	City string `json:"city"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state of
	// the address.
	State string `json:"state"`
	// The ZIP code of the address.
	Zip string `json:"zip"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
}

// EntityCreateParamsGovernmentAuthorityAuthorizedPerson models an Increase API
// object.
type EntityCreateParamsGovernmentAuthorityAuthorizedPerson struct {
	// The person's legal name.
	Name string `json:"name"`
}

// EntityCreateParamsJoint details of the joint entity to create. Required if
// `structure` is equal to
// `joint`.
type EntityCreateParamsJoint struct {
	// The two individuals that share control of the entity.
	Individuals []EntityCreateParamsJointIndividual `json:"individuals"`
}

// EntityCreateParamsJointIndividual models an Increase API object.
type EntityCreateParamsJointIndividual struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address EntityCreateParamsJointIndividualsAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification EntityCreateParamsJointIndividualsIdentification `json:"identification"`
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

// EntityCreateParamsJointIndividualsAddress the individual's physical address.
// Mail receiving locations like PO Boxes and
// PMB's are disallowed.
type EntityCreateParamsJointIndividualsAddress struct {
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

// EntityCreateParamsJointIndividualsIdentification A means of verifying the
// person's identity.
type EntityCreateParamsJointIndividualsIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityCreateParamsJointIndividualsIdentificationMethod `json:"method"`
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
	DriversLicense *EntityCreateParamsJointIndividualsIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *EntityCreateParamsJointIndividualsIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *EntityCreateParamsJointIndividualsIdentificationPassport `json:"passport,omitempty"`
}

// EntityCreateParamsJointIndividualsIdentificationDriversLicense information
// about the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type EntityCreateParamsJointIndividualsIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// EntityCreateParamsJointIndividualsIdentificationOther information about the
// identification document provided. Required if `method` is
// equal to `other`.
type EntityCreateParamsJointIndividualsIdentificationOther struct {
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

// EntityCreateParamsJointIndividualsIdentificationPassport information about
// the passport used for identification. Required if `method` is
// equal to `passport`.
type EntityCreateParamsJointIndividualsIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// EntityCreateParamsNaturalPerson details of the natural person entity to
// create. Required if `structure` is equal
// to `natural_person`. Natural people entities should be submitted with
// `social_security_number` or `individual_taxpayer_identification_number`
// identification methods.
type EntityCreateParamsNaturalPerson struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address EntityCreateParamsNaturalPersonAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification EntityCreateParamsNaturalPersonIdentification `json:"identification"`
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

// EntityCreateParamsNaturalPersonAddress the individual's physical address.
// Mail receiving locations like PO Boxes and
// PMB's are disallowed.
type EntityCreateParamsNaturalPersonAddress struct {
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

// EntityCreateParamsNaturalPersonIdentification A means of verifying the
// person's identity.
type EntityCreateParamsNaturalPersonIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityCreateParamsNaturalPersonIdentificationMethod `json:"method"`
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
	DriversLicense *EntityCreateParamsNaturalPersonIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *EntityCreateParamsNaturalPersonIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *EntityCreateParamsNaturalPersonIdentificationPassport `json:"passport,omitempty"`
}

// EntityCreateParamsNaturalPersonIdentificationDriversLicense information
// about the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type EntityCreateParamsNaturalPersonIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// EntityCreateParamsNaturalPersonIdentificationOther information about the
// identification document provided. Required if `method` is
// equal to `other`.
type EntityCreateParamsNaturalPersonIdentificationOther struct {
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

// EntityCreateParamsNaturalPersonIdentificationPassport information about the
// passport used for identification. Required if `method` is
// equal to `passport`.
type EntityCreateParamsNaturalPersonIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// EntityCreateParamsRiskRating an assessment of the entity's potential risk of
// involvement in financial crimes,
// such as money laundering.
type EntityCreateParamsRiskRating struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// risk
	// rating was performed.
	RatedAt time.Time `json:"rated_at"`
	// The rating given to this entity.
	Rating EntityCreateParamsRiskRatingRating `json:"rating"`
}

// EntityCreateParamsSupplementalDocument models an Increase API object.
type EntityCreateParamsSupplementalDocument struct {
	// The identifier of the File containing the document.
	FileID string `json:"file_id"`
}

// EntityCreateParamsTermsAgreement models an Increase API object.
type EntityCreateParamsTermsAgreement struct {
	// The timestamp of when the Entity agreed to the terms.
	AgreedAt time.Time `json:"agreed_at"`
	// The IP address the Entity accessed reviewed the terms from.
	IPAddress string `json:"ip_address"`
	// The URL of the terms agreement. This link will be provided by your bank
	// partner.
	TermsURL string `json:"terms_url"`
}

// EntityCreateParamsThirdPartyVerification if you are using a third-party
// service for identity verification, you can use
// this field to associate this Entity with the identifier that represents them
// in
// that service.
type EntityCreateParamsThirdPartyVerification struct {
	// The reference identifier for the third party verification.
	Reference string `json:"reference"`
	// The vendor that was used to perform the verification.
	Vendor EntityCreateParamsThirdPartyVerificationVendor `json:"vendor"`
}

// EntityCreateParamsTrust details of the trust entity to create. Required if
// `structure` is equal to
// `trust`.
type EntityCreateParamsTrust struct {
	// The trust's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address EntityCreateParamsTrustAddress `json:"address"`
	// Whether the trust is `revocable` or `irrevocable`. Irrevocable trusts
	// require
	// their own Employer Identification Number. Revocable trusts require
	// information
	// about the individual `grantor` who created the trust.
	Category EntityCreateParamsTrustCategory `json:"category"`
	// The legal name of the trust.
	Name string `json:"name"`
	// The trustees of the trust.
	Trustees []EntityCreateParamsTrustTrustee `json:"trustees"`
	// The identifier of the File containing the formation document of the trust.
	FormationDocumentFileID *string `json:"formation_document_file_id,omitempty"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state in
	// which the trust was formed.
	FormationState *string `json:"formation_state,omitempty"`
	// The grantor of the trust. Required if `category` is equal to `revocable`.
	Grantor *EntityCreateParamsTrustGrantor `json:"grantor,omitempty"`
	// The Employer Identification Number (EIN) for the trust. Submit nine digits
	// with
	// no dashes or other separators. Required if `category` is equal to
	// `irrevocable`.
	TaxIdentifier *string `json:"tax_identifier,omitempty"`
}

// EntityCreateParamsTrustAddress the trust's physical address. Mail receiving
// locations like PO Boxes and PMB's
// are disallowed.
type EntityCreateParamsTrustAddress struct {
	// The city of the address.
	City string `json:"city"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state of
	// the address.
	State string `json:"state"`
	// The ZIP code of the address.
	Zip string `json:"zip"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
}

// EntityCreateParamsTrustTrustee models an Increase API object.
type EntityCreateParamsTrustTrustee struct {
	// The structure of the trustee.
	Structure EntityCreateParamsTrustTrusteesStructure `json:"structure"`
	// Details of the individual trustee. Within the trustee object, this is
	// required
	// if `structure` is equal to `individual`.
	Individual *EntityCreateParamsTrustTrusteesIndividual `json:"individual,omitempty"`
}

// EntityCreateParamsTrustTrusteesIndividual details of the individual trustee.
// Within the trustee object, this is required
// if `structure` is equal to `individual`.
type EntityCreateParamsTrustTrusteesIndividual struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address EntityCreateParamsTrustTrusteesIndividualAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification EntityCreateParamsTrustTrusteesIndividualIdentification `json:"identification"`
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

// EntityCreateParamsTrustTrusteesIndividualAddress the individual's physical
// address. Mail receiving locations like PO Boxes and
// PMB's are disallowed.
type EntityCreateParamsTrustTrusteesIndividualAddress struct {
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

// EntityCreateParamsTrustTrusteesIndividualIdentification A means of verifying
// the person's identity.
type EntityCreateParamsTrustTrusteesIndividualIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityCreateParamsTrustTrusteesIndividualIdentificationMethod `json:"method"`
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
	DriversLicense *EntityCreateParamsTrustTrusteesIndividualIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *EntityCreateParamsTrustTrusteesIndividualIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *EntityCreateParamsTrustTrusteesIndividualIdentificationPassport `json:"passport,omitempty"`
}

// EntityCreateParamsTrustTrusteesIndividualIdentificationDriversLicense information
// about the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type EntityCreateParamsTrustTrusteesIndividualIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// EntityCreateParamsTrustTrusteesIndividualIdentificationOther information
// about the identification document provided. Required if `method` is
// equal to `other`.
type EntityCreateParamsTrustTrusteesIndividualIdentificationOther struct {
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

// EntityCreateParamsTrustTrusteesIndividualIdentificationPassport information
// about the passport used for identification. Required if `method` is
// equal to `passport`.
type EntityCreateParamsTrustTrusteesIndividualIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// EntityCreateParamsTrustGrantor the grantor of the trust. Required if
// `category` is equal to `revocable`.
type EntityCreateParamsTrustGrantor struct {
	// The individual's physical address. Mail receiving locations like PO Boxes
	// and
	// PMB's are disallowed.
	Address EntityCreateParamsTrustGrantorAddress `json:"address"`
	// The person's date of birth in YYYY-MM-DD format.
	DateOfBirth time.Time `json:"date_of_birth"`
	// A means of verifying the person's identity.
	Identification EntityCreateParamsTrustGrantorIdentification `json:"identification"`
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

// EntityCreateParamsTrustGrantorAddress the individual's physical address.
// Mail receiving locations like PO Boxes and
// PMB's are disallowed.
type EntityCreateParamsTrustGrantorAddress struct {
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

// EntityCreateParamsTrustGrantorIdentification A means of verifying the
// person's identity.
type EntityCreateParamsTrustGrantorIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityCreateParamsTrustGrantorIdentificationMethod `json:"method"`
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
	DriversLicense *EntityCreateParamsTrustGrantorIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *EntityCreateParamsTrustGrantorIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *EntityCreateParamsTrustGrantorIdentificationPassport `json:"passport,omitempty"`
}

// EntityCreateParamsTrustGrantorIdentificationDriversLicense information about
// the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type EntityCreateParamsTrustGrantorIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// EntityCreateParamsTrustGrantorIdentificationOther information about the
// identification document provided. Required if `method` is
// equal to `other`.
type EntityCreateParamsTrustGrantorIdentificationOther struct {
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

// EntityCreateParamsTrustGrantorIdentificationPassport information about the
// passport used for identification. Required if `method` is
// equal to `passport`.
type EntityCreateParamsTrustGrantorIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// EntityUpdateParams models an Increase API object.
type EntityUpdateParams struct {
	// Details of the corporation entity to update. If you specify this parameter
	// and
	// the entity is not a corporation, the request will fail.
	Corporation *EntityUpdateParamsCorporation `json:"corporation,omitempty"`
	// When your user last confirmed the Entity's details. Depending on your
	// program,
	// you may be required to affirmatively confirm details with your users on an
	// annual basis.
	DetailsConfirmedAt *time.Time `json:"details_confirmed_at,omitempty"`
	// Details of the government authority entity to update. If you specify this
	// parameter and the entity is not a government authority, the request will
	// fail.
	GovernmentAuthority *EntityUpdateParamsGovernmentAuthority `json:"government_authority,omitempty"`
	// Details of the natural person entity to update. If you specify this
	// parameter
	// and the entity is not a natural person, the request will fail.
	NaturalPerson *EntityUpdateParamsNaturalPerson `json:"natural_person,omitempty"`
	// An assessment of the entity’s potential risk of involvement in financial
	// crimes,
	// such as money laundering.
	RiskRating *EntityUpdateParamsRiskRating `json:"risk_rating,omitempty"`
	// New terms that the Entity agreed to. Not all programs are required to submit
	// this data. This will not archive previously submitted terms.
	TermsAgreements []EntityUpdateParamsTermsAgreement `json:"terms_agreements,omitempty"`
	// If you are using a third-party service for identity verification, you can
	// use
	// this field to associate this Entity with the identifier that represents them
	// in
	// that service.
	ThirdPartyVerification *EntityUpdateParamsThirdPartyVerification `json:"third_party_verification,omitempty"`
	// Details of the trust entity to update. If you specify this parameter and the
	// entity is not a trust, the request will fail.
	Trust *EntityUpdateParamsTrust `json:"trust,omitempty"`
}

// EntityUpdateParamsCorporation details of the corporation entity to update.
// If you specify this parameter and
// the entity is not a corporation, the request will fail.
type EntityUpdateParamsCorporation struct {
	// The entity's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address *EntityUpdateParamsCorporationAddress `json:"address,omitempty"`
	// An email address for the business. Not every program requires an email for
	// submitted Entities.
	Email *string `json:"email,omitempty"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// corporation's state of incorporation.
	IncorporationState *string `json:"incorporation_state,omitempty"`
	// The North American Industry Classification System (NAICS) code for the
	// corporation's primary line of business. This is a number, like `5132` for
	// `Software Publishers`. A full list of classification codes is available
	// [here](https://increase.com/documentation/data-dictionary#north-american-industry-classification-system-codes).
	IndustryCode *string `json:"industry_code,omitempty"`
	// The legal identifier of the corporation. This is usually the Employer
	// Identification Number (EIN).
	LegalIdentifier *EntityUpdateParamsCorporationLegalIdentifier `json:"legal_identifier,omitempty"`
	// The legal name of the corporation.
	Name *string `json:"name,omitempty"`
	// A website for the business. Not every program requires a website for
	// submitted
	// Entities.
	Website *string `json:"website,omitempty"`
}

// EntityUpdateParamsCorporationAddress the entity's physical address. Mail
// receiving locations like PO Boxes and PMB's
// are disallowed.
type EntityUpdateParamsCorporationAddress struct {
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

// EntityUpdateParamsCorporationLegalIdentifier the legal identifier of the
// corporation. This is usually the Employer
// Identification Number (EIN).
type EntityUpdateParamsCorporationLegalIdentifier struct {
	// The legal identifier itself. For US Employer Identification Numbers, submit
	// nine
	// digits with no dashes or other separators.
	Value string `json:"value"`
	// The category of the legal identifier.
	Category *EntityUpdateParamsCorporationLegalIdentifierCategory `json:"category,omitempty"`
}

// EntityUpdateParamsGovernmentAuthority details of the government authority
// entity to update. If you specify this
// parameter and the entity is not a government authority, the request will
// fail.
type EntityUpdateParamsGovernmentAuthority struct {
	// The entity's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address *EntityUpdateParamsGovernmentAuthorityAddress `json:"address,omitempty"`
	// The legal name of the government authority.
	Name *string `json:"name,omitempty"`
}

// EntityUpdateParamsGovernmentAuthorityAddress the entity's physical address.
// Mail receiving locations like PO Boxes and PMB's
// are disallowed.
type EntityUpdateParamsGovernmentAuthorityAddress struct {
	// The city of the address.
	City string `json:"city"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state of
	// the address.
	State string `json:"state"`
	// The ZIP code of the address.
	Zip string `json:"zip"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
}

// EntityUpdateParamsNaturalPerson details of the natural person entity to
// update. If you specify this parameter
// and the entity is not a natural person, the request will fail.
type EntityUpdateParamsNaturalPerson struct {
	// The entity's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address *EntityUpdateParamsNaturalPersonAddress `json:"address,omitempty"`
	// The identification method for an individual can only be a passport, driver's
	// license, or other document if you've confirmed the individual does not have
	// a US
	// tax id (either a Social Security Number or Individual Taxpayer
	// Identification
	// Number).
	ConfirmedNoUsTaxID *bool `json:"confirmed_no_us_tax_id,omitempty"`
	// A means of verifying the person's identity.
	Identification *EntityUpdateParamsNaturalPersonIdentification `json:"identification,omitempty"`
	// The legal name of the natural person.
	Name *string `json:"name,omitempty"`
}

// EntityUpdateParamsNaturalPersonAddress the entity's physical address. Mail
// receiving locations like PO Boxes and PMB's
// are disallowed.
type EntityUpdateParamsNaturalPersonAddress struct {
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

// EntityUpdateParamsNaturalPersonIdentification A means of verifying the
// person's identity.
type EntityUpdateParamsNaturalPersonIdentification struct {
	// A method that can be used to verify the individual's identity.
	Method EntityUpdateParamsNaturalPersonIdentificationMethod `json:"method"`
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
	DriversLicense *EntityUpdateParamsNaturalPersonIdentificationDriversLicense `json:"drivers_license,omitempty"`
	// Information about the identification document provided. Required if `method`
	// is
	// equal to `other`.
	Other *EntityUpdateParamsNaturalPersonIdentificationOther `json:"other,omitempty"`
	// Information about the passport used for identification. Required if `method`
	// is
	// equal to `passport`.
	Passport *EntityUpdateParamsNaturalPersonIdentificationPassport `json:"passport,omitempty"`
}

// EntityUpdateParamsNaturalPersonIdentificationDriversLicense information
// about the United States driver's license used for identification.
// Required if `method` is equal to `drivers_license`.
type EntityUpdateParamsNaturalPersonIdentificationDriversLicense struct {
	// The driver's license's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the front of the driver's license.
	FileID string `json:"file_id"`
	// The state that issued the provided driver's license.
	State string `json:"state"`
	// The identifier of the File containing the back of the driver's license.
	BackFileID *string `json:"back_file_id,omitempty"`
}

// EntityUpdateParamsNaturalPersonIdentificationOther information about the
// identification document provided. Required if `method` is
// equal to `other`.
type EntityUpdateParamsNaturalPersonIdentificationOther struct {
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

// EntityUpdateParamsNaturalPersonIdentificationPassport information about the
// passport used for identification. Required if `method` is
// equal to `passport`.
type EntityUpdateParamsNaturalPersonIdentificationPassport struct {
	// The two-character ISO 3166-1 code representing the country that issued the
	// document (e.g., `US`).
	Country string `json:"country"`
	// The passport's expiration date in YYYY-MM-DD format.
	ExpirationDate time.Time `json:"expiration_date"`
	// The identifier of the File containing the passport.
	FileID string `json:"file_id"`
}

// EntityUpdateParamsRiskRating an assessment of the entity’s potential risk of
// involvement in financial crimes,
// such as money laundering.
type EntityUpdateParamsRiskRating struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// risk
	// rating was performed.
	RatedAt time.Time `json:"rated_at"`
	// The rating given to this entity.
	Rating EntityUpdateParamsRiskRatingRating `json:"rating"`
}

// EntityUpdateParamsTermsAgreement models an Increase API object.
type EntityUpdateParamsTermsAgreement struct {
	// The timestamp of when the Entity agreed to the terms.
	AgreedAt time.Time `json:"agreed_at"`
	// The IP address the Entity accessed reviewed the terms from.
	IPAddress string `json:"ip_address"`
	// The URL of the terms agreement. This link will be provided by your bank
	// partner.
	TermsURL string `json:"terms_url"`
}

// EntityUpdateParamsThirdPartyVerification if you are using a third-party
// service for identity verification, you can use
// this field to associate this Entity with the identifier that represents them
// in
// that service.
type EntityUpdateParamsThirdPartyVerification struct {
	// The reference identifier for the third party verification.
	Reference string `json:"reference"`
	// The vendor that was used to perform the verification.
	Vendor EntityUpdateParamsThirdPartyVerificationVendor `json:"vendor"`
}

// EntityUpdateParamsTrust details of the trust entity to update. If you
// specify this parameter and the
// entity is not a trust, the request will fail.
type EntityUpdateParamsTrust struct {
	// The entity's physical address. Mail receiving locations like PO Boxes and
	// PMB's
	// are disallowed.
	Address *EntityUpdateParamsTrustAddress `json:"address,omitempty"`
	// The legal name of the trust.
	Name *string `json:"name,omitempty"`
}

// EntityUpdateParamsTrustAddress the entity's physical address. Mail receiving
// locations like PO Boxes and PMB's
// are disallowed.
type EntityUpdateParamsTrustAddress struct {
	// The city of the address.
	City string `json:"city"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state of
	// the address.
	State string `json:"state"`
	// The ZIP code of the address.
	Zip string `json:"zip"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
}

// EntityListParams models an Increase API object.
type EntityListParams struct {
	CreatedAt *EntityListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit            *int64                            `json:"limit,omitempty"`
	Status           *EntityListParamsStatus           `json:"status,omitempty"`
	ValidationStatus *EntityListParamsValidationStatus `json:"validation_status,omitempty"`
}

// EntityListParamsCreatedAt models an Increase API object.
type EntityListParamsCreatedAt struct {
	// Return results after this [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	After *time.Time `json:"after,omitempty"`
	// Return results before this [ISO
	// 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	Before *time.Time `json:"before,omitempty"`
	// Return results on or after this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrAfter *time.Time `json:"on_or_after,omitempty"`
	// Return results on or before this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrBefore *time.Time `json:"on_or_before,omitempty"`
}

// EntityListParamsStatus models an Increase API object.
type EntityListParamsStatus struct {
	// Filter Entities for those with the specified status or statuses. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []EntityListParamsStatusIn `json:"in,omitempty"`
}

// EntityListParamsValidationStatus models an Increase API object.
type EntityListParamsValidationStatus struct {
	// Filter Entities for those with the specified validation status. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []EntityListParamsValidationStatusIn `json:"in,omitempty"`
}

// EntityCorporationBeneficialOwnersIndividualIdentificationMethod A method
// that can be used to verify the individual's identity.
type EntityCorporationBeneficialOwnersIndividualIdentificationMethod string

const (
	EntityCorporationBeneficialOwnersIndividualIdentificationMethodSocialSecurityNumber                   EntityCorporationBeneficialOwnersIndividualIdentificationMethod = "social_security_number"
	EntityCorporationBeneficialOwnersIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber EntityCorporationBeneficialOwnersIndividualIdentificationMethod = "individual_taxpayer_identification_number"
	EntityCorporationBeneficialOwnersIndividualIdentificationMethodPassport                               EntityCorporationBeneficialOwnersIndividualIdentificationMethod = "passport"
	EntityCorporationBeneficialOwnersIndividualIdentificationMethodDriversLicense                         EntityCorporationBeneficialOwnersIndividualIdentificationMethod = "drivers_license"
	EntityCorporationBeneficialOwnersIndividualIdentificationMethodOther                                  EntityCorporationBeneficialOwnersIndividualIdentificationMethod = "other"
)

// IsKnown reports whether EntityCorporationBeneficialOwnersIndividualIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCorporationBeneficialOwnersIndividualIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityCorporationBeneficialOwnersIndividualIdentificationMethodSocialSecurityNumber, EntityCorporationBeneficialOwnersIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityCorporationBeneficialOwnersIndividualIdentificationMethodPassport, EntityCorporationBeneficialOwnersIndividualIdentificationMethodDriversLicense, EntityCorporationBeneficialOwnersIndividualIdentificationMethodOther:
		return true
	}
	return false
}

// EntityCorporationBeneficialOwnersProng models an Increase API object.
type EntityCorporationBeneficialOwnersProng string

const (
	EntityCorporationBeneficialOwnersProngOwnership EntityCorporationBeneficialOwnersProng = "ownership"
	EntityCorporationBeneficialOwnersProngControl   EntityCorporationBeneficialOwnersProng = "control"
)

// IsKnown reports whether EntityCorporationBeneficialOwnersProng is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCorporationBeneficialOwnersProng) IsKnown() bool {
	switch r {
	case EntityCorporationBeneficialOwnersProngOwnership, EntityCorporationBeneficialOwnersProngControl:
		return true
	}
	return false
}

// EntityCorporationBeneficialOwnershipExemptionReason if the entity is exempt
// from the requirement to submit beneficial owners, the
// justification for the exemption.
type EntityCorporationBeneficialOwnershipExemptionReason string

const (
	EntityCorporationBeneficialOwnershipExemptionReasonRegulatedFinancialInstitution EntityCorporationBeneficialOwnershipExemptionReason = "regulated_financial_institution"
	EntityCorporationBeneficialOwnershipExemptionReasonPubliclyTradedCompany         EntityCorporationBeneficialOwnershipExemptionReason = "publicly_traded_company"
	EntityCorporationBeneficialOwnershipExemptionReasonPublicEntity                  EntityCorporationBeneficialOwnershipExemptionReason = "public_entity"
	EntityCorporationBeneficialOwnershipExemptionReasonOther                         EntityCorporationBeneficialOwnershipExemptionReason = "other"
)

// IsKnown reports whether EntityCorporationBeneficialOwnershipExemptionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCorporationBeneficialOwnershipExemptionReason) IsKnown() bool {
	switch r {
	case EntityCorporationBeneficialOwnershipExemptionReasonRegulatedFinancialInstitution, EntityCorporationBeneficialOwnershipExemptionReasonPubliclyTradedCompany, EntityCorporationBeneficialOwnershipExemptionReasonPublicEntity, EntityCorporationBeneficialOwnershipExemptionReasonOther:
		return true
	}
	return false
}

// EntityCorporationLegalIdentifierCategory the category of the legal
// identifier.
type EntityCorporationLegalIdentifierCategory string

const (
	EntityCorporationLegalIdentifierCategoryUsEmployerIdentificationNumber EntityCorporationLegalIdentifierCategory = "us_employer_identification_number"
	EntityCorporationLegalIdentifierCategoryOther                          EntityCorporationLegalIdentifierCategory = "other"
)

// IsKnown reports whether EntityCorporationLegalIdentifierCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCorporationLegalIdentifierCategory) IsKnown() bool {
	switch r {
	case EntityCorporationLegalIdentifierCategoryUsEmployerIdentificationNumber, EntityCorporationLegalIdentifierCategoryOther:
		return true
	}
	return false
}

// EntityGovernmentAuthorityCategory the category of the government authority.
type EntityGovernmentAuthorityCategory string

const (
	EntityGovernmentAuthorityCategoryMunicipality    EntityGovernmentAuthorityCategory = "municipality"
	EntityGovernmentAuthorityCategoryStateAgency     EntityGovernmentAuthorityCategory = "state_agency"
	EntityGovernmentAuthorityCategoryStateGovernment EntityGovernmentAuthorityCategory = "state_government"
	EntityGovernmentAuthorityCategoryFederalAgency   EntityGovernmentAuthorityCategory = "federal_agency"
)

// IsKnown reports whether EntityGovernmentAuthorityCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityGovernmentAuthorityCategory) IsKnown() bool {
	switch r {
	case EntityGovernmentAuthorityCategoryMunicipality, EntityGovernmentAuthorityCategoryStateAgency, EntityGovernmentAuthorityCategoryStateGovernment, EntityGovernmentAuthorityCategoryFederalAgency:
		return true
	}
	return false
}

// EntityJointIndividualsIdentificationMethod A method that can be used to
// verify the individual's identity.
type EntityJointIndividualsIdentificationMethod string

const (
	EntityJointIndividualsIdentificationMethodSocialSecurityNumber                   EntityJointIndividualsIdentificationMethod = "social_security_number"
	EntityJointIndividualsIdentificationMethodIndividualTaxpayerIdentificationNumber EntityJointIndividualsIdentificationMethod = "individual_taxpayer_identification_number"
	EntityJointIndividualsIdentificationMethodPassport                               EntityJointIndividualsIdentificationMethod = "passport"
	EntityJointIndividualsIdentificationMethodDriversLicense                         EntityJointIndividualsIdentificationMethod = "drivers_license"
	EntityJointIndividualsIdentificationMethodOther                                  EntityJointIndividualsIdentificationMethod = "other"
)

// IsKnown reports whether EntityJointIndividualsIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityJointIndividualsIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityJointIndividualsIdentificationMethodSocialSecurityNumber, EntityJointIndividualsIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityJointIndividualsIdentificationMethodPassport, EntityJointIndividualsIdentificationMethodDriversLicense, EntityJointIndividualsIdentificationMethodOther:
		return true
	}
	return false
}

// EntityNaturalPersonIdentificationMethod A method that can be used to verify
// the individual's identity.
type EntityNaturalPersonIdentificationMethod string

const (
	EntityNaturalPersonIdentificationMethodSocialSecurityNumber                   EntityNaturalPersonIdentificationMethod = "social_security_number"
	EntityNaturalPersonIdentificationMethodIndividualTaxpayerIdentificationNumber EntityNaturalPersonIdentificationMethod = "individual_taxpayer_identification_number"
	EntityNaturalPersonIdentificationMethodPassport                               EntityNaturalPersonIdentificationMethod = "passport"
	EntityNaturalPersonIdentificationMethodDriversLicense                         EntityNaturalPersonIdentificationMethod = "drivers_license"
	EntityNaturalPersonIdentificationMethodOther                                  EntityNaturalPersonIdentificationMethod = "other"
)

// IsKnown reports whether EntityNaturalPersonIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityNaturalPersonIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityNaturalPersonIdentificationMethodSocialSecurityNumber, EntityNaturalPersonIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityNaturalPersonIdentificationMethodPassport, EntityNaturalPersonIdentificationMethodDriversLicense, EntityNaturalPersonIdentificationMethodOther:
		return true
	}
	return false
}

// EntityRiskRatingRating the rating given to this entity.
type EntityRiskRatingRating string

const (
	EntityRiskRatingRatingLow    EntityRiskRatingRating = "low"
	EntityRiskRatingRatingMedium EntityRiskRatingRating = "medium"
	EntityRiskRatingRatingHigh   EntityRiskRatingRating = "high"
)

// IsKnown reports whether EntityRiskRatingRating is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityRiskRatingRating) IsKnown() bool {
	switch r {
	case EntityRiskRatingRatingLow, EntityRiskRatingRatingMedium, EntityRiskRatingRatingHigh:
		return true
	}
	return false
}

// EntityStatus the status of the entity.
type EntityStatus string

const (
	EntityStatusActive   EntityStatus = "active"
	EntityStatusArchived EntityStatus = "archived"
	EntityStatusDisabled EntityStatus = "disabled"
)

// IsKnown reports whether EntityStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityStatus) IsKnown() bool {
	switch r {
	case EntityStatusActive, EntityStatusArchived, EntityStatusDisabled:
		return true
	}
	return false
}

// EntityStructure the entity's legal structure.
type EntityStructure string

const (
	EntityStructureCorporation         EntityStructure = "corporation"
	EntityStructureNaturalPerson       EntityStructure = "natural_person"
	EntityStructureJoint               EntityStructure = "joint"
	EntityStructureTrust               EntityStructure = "trust"
	EntityStructureGovernmentAuthority EntityStructure = "government_authority"
)

// IsKnown reports whether EntityStructure is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityStructure) IsKnown() bool {
	switch r {
	case EntityStructureCorporation, EntityStructureNaturalPerson, EntityStructureJoint, EntityStructureTrust, EntityStructureGovernmentAuthority:
		return true
	}
	return false
}

// EntityThirdPartyVerificationVendor the vendor that was used to perform the
// verification.
type EntityThirdPartyVerificationVendor string

const (
	EntityThirdPartyVerificationVendorAlloy   EntityThirdPartyVerificationVendor = "alloy"
	EntityThirdPartyVerificationVendorMiddesk EntityThirdPartyVerificationVendor = "middesk"
	EntityThirdPartyVerificationVendorOscilar EntityThirdPartyVerificationVendor = "oscilar"
	EntityThirdPartyVerificationVendorPersona EntityThirdPartyVerificationVendor = "persona"
	EntityThirdPartyVerificationVendorTaktile EntityThirdPartyVerificationVendor = "taktile"
)

// IsKnown reports whether EntityThirdPartyVerificationVendor is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityThirdPartyVerificationVendor) IsKnown() bool {
	switch r {
	case EntityThirdPartyVerificationVendorAlloy, EntityThirdPartyVerificationVendorMiddesk, EntityThirdPartyVerificationVendorOscilar, EntityThirdPartyVerificationVendorPersona, EntityThirdPartyVerificationVendorTaktile:
		return true
	}
	return false
}

// EntityTrustCategory whether the trust is `revocable` or `irrevocable`.
type EntityTrustCategory string

const (
	EntityTrustCategoryRevocable   EntityTrustCategory = "revocable"
	EntityTrustCategoryIrrevocable EntityTrustCategory = "irrevocable"
)

// IsKnown reports whether EntityTrustCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityTrustCategory) IsKnown() bool {
	switch r {
	case EntityTrustCategoryRevocable, EntityTrustCategoryIrrevocable:
		return true
	}
	return false
}

// EntityTrustGrantorIdentificationMethod A method that can be used to verify
// the individual's identity.
type EntityTrustGrantorIdentificationMethod string

const (
	EntityTrustGrantorIdentificationMethodSocialSecurityNumber                   EntityTrustGrantorIdentificationMethod = "social_security_number"
	EntityTrustGrantorIdentificationMethodIndividualTaxpayerIdentificationNumber EntityTrustGrantorIdentificationMethod = "individual_taxpayer_identification_number"
	EntityTrustGrantorIdentificationMethodPassport                               EntityTrustGrantorIdentificationMethod = "passport"
	EntityTrustGrantorIdentificationMethodDriversLicense                         EntityTrustGrantorIdentificationMethod = "drivers_license"
	EntityTrustGrantorIdentificationMethodOther                                  EntityTrustGrantorIdentificationMethod = "other"
)

// IsKnown reports whether EntityTrustGrantorIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityTrustGrantorIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityTrustGrantorIdentificationMethodSocialSecurityNumber, EntityTrustGrantorIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityTrustGrantorIdentificationMethodPassport, EntityTrustGrantorIdentificationMethodDriversLicense, EntityTrustGrantorIdentificationMethodOther:
		return true
	}
	return false
}

// EntityTrustTrusteesIndividualIdentificationMethod A method that can be used
// to verify the individual's identity.
type EntityTrustTrusteesIndividualIdentificationMethod string

const (
	EntityTrustTrusteesIndividualIdentificationMethodSocialSecurityNumber                   EntityTrustTrusteesIndividualIdentificationMethod = "social_security_number"
	EntityTrustTrusteesIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber EntityTrustTrusteesIndividualIdentificationMethod = "individual_taxpayer_identification_number"
	EntityTrustTrusteesIndividualIdentificationMethodPassport                               EntityTrustTrusteesIndividualIdentificationMethod = "passport"
	EntityTrustTrusteesIndividualIdentificationMethodDriversLicense                         EntityTrustTrusteesIndividualIdentificationMethod = "drivers_license"
	EntityTrustTrusteesIndividualIdentificationMethodOther                                  EntityTrustTrusteesIndividualIdentificationMethod = "other"
)

// IsKnown reports whether EntityTrustTrusteesIndividualIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityTrustTrusteesIndividualIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityTrustTrusteesIndividualIdentificationMethodSocialSecurityNumber, EntityTrustTrusteesIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityTrustTrusteesIndividualIdentificationMethodPassport, EntityTrustTrusteesIndividualIdentificationMethodDriversLicense, EntityTrustTrusteesIndividualIdentificationMethodOther:
		return true
	}
	return false
}

// EntityTrustTrusteesStructure the structure of the trustee. Will always be
// equal to `individual`.
type EntityTrustTrusteesStructure string

const (
	EntityTrustTrusteesStructureIndividual EntityTrustTrusteesStructure = "individual"
)

// IsKnown reports whether EntityTrustTrusteesStructure is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityTrustTrusteesStructure) IsKnown() bool {
	return r == EntityTrustTrusteesStructureIndividual
}

// EntityType A constant representing the object's type. For this resource it
// will always be
// `entity`.
type EntityType string

const (
	EntityTypeEntity EntityType = "entity"
)

// IsKnown reports whether EntityType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityType) IsKnown() bool {
	return r == EntityTypeEntity
}

// EntityValidationIssuesBeneficialOwnerAddressReason the reason the address is
// invalid.
type EntityValidationIssuesBeneficialOwnerAddressReason string

const (
	EntityValidationIssuesBeneficialOwnerAddressReasonMailboxAddress EntityValidationIssuesBeneficialOwnerAddressReason = "mailbox_address"
)

// IsKnown reports whether EntityValidationIssuesBeneficialOwnerAddressReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityValidationIssuesBeneficialOwnerAddressReason) IsKnown() bool {
	return r == EntityValidationIssuesBeneficialOwnerAddressReasonMailboxAddress
}

// EntityValidationIssuesCategory the type of issue. We may add additional
// possible values for this enum over
// time; your application should be able to handle such additions gracefully.
type EntityValidationIssuesCategory string

const (
	EntityValidationIssuesCategoryEntityTaxIdentifier     EntityValidationIssuesCategory = "entity_tax_identifier"
	EntityValidationIssuesCategoryEntityAddress           EntityValidationIssuesCategory = "entity_address"
	EntityValidationIssuesCategoryBeneficialOwnerIdentity EntityValidationIssuesCategory = "beneficial_owner_identity"
	EntityValidationIssuesCategoryBeneficialOwnerAddress  EntityValidationIssuesCategory = "beneficial_owner_address"
)

// IsKnown reports whether EntityValidationIssuesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityValidationIssuesCategory) IsKnown() bool {
	switch r {
	case EntityValidationIssuesCategoryEntityTaxIdentifier, EntityValidationIssuesCategoryEntityAddress, EntityValidationIssuesCategoryBeneficialOwnerIdentity, EntityValidationIssuesCategoryBeneficialOwnerAddress:
		return true
	}
	return false
}

// EntityValidationIssuesEntityAddressReason the reason the address is invalid.
type EntityValidationIssuesEntityAddressReason string

const (
	EntityValidationIssuesEntityAddressReasonMailboxAddress EntityValidationIssuesEntityAddressReason = "mailbox_address"
)

// IsKnown reports whether EntityValidationIssuesEntityAddressReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityValidationIssuesEntityAddressReason) IsKnown() bool {
	return r == EntityValidationIssuesEntityAddressReasonMailboxAddress
}

// EntityValidationStatus the validation status for the entity. If the status
// is `invalid`, the `issues`
// array will be populated.
type EntityValidationStatus string

const (
	EntityValidationStatusPending EntityValidationStatus = "pending"
	EntityValidationStatusValid   EntityValidationStatus = "valid"
	EntityValidationStatusInvalid EntityValidationStatus = "invalid"
)

// IsKnown reports whether EntityValidationStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityValidationStatus) IsKnown() bool {
	switch r {
	case EntityValidationStatusPending, EntityValidationStatusValid, EntityValidationStatusInvalid:
		return true
	}
	return false
}

// EntityCreateParamsStructure the type of Entity to create.
type EntityCreateParamsStructure string

const (
	EntityCreateParamsStructureCorporation         EntityCreateParamsStructure = "corporation"
	EntityCreateParamsStructureNaturalPerson       EntityCreateParamsStructure = "natural_person"
	EntityCreateParamsStructureJoint               EntityCreateParamsStructure = "joint"
	EntityCreateParamsStructureTrust               EntityCreateParamsStructure = "trust"
	EntityCreateParamsStructureGovernmentAuthority EntityCreateParamsStructure = "government_authority"
)

// IsKnown reports whether EntityCreateParamsStructure is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsStructure) IsKnown() bool {
	switch r {
	case EntityCreateParamsStructureCorporation, EntityCreateParamsStructureNaturalPerson, EntityCreateParamsStructureJoint, EntityCreateParamsStructureTrust, EntityCreateParamsStructureGovernmentAuthority:
		return true
	}
	return false
}

// EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod A
// method that can be used to verify the individual's identity.
type EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod string

const (
	EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodSocialSecurityNumber                   EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod = "social_security_number"
	EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod = "individual_taxpayer_identification_number"
	EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodPassport                               EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod = "passport"
	EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodDriversLicense                         EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod = "drivers_license"
	EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodOther                                  EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod = "other"
)

// IsKnown reports whether EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodSocialSecurityNumber, EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodPassport, EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodDriversLicense, EntityCreateParamsCorporationBeneficialOwnersIndividualIdentificationMethodOther:
		return true
	}
	return false
}

// EntityCreateParamsCorporationBeneficialOwnersProng models an Increase API
// object.
type EntityCreateParamsCorporationBeneficialOwnersProng string

const (
	EntityCreateParamsCorporationBeneficialOwnersProngOwnership EntityCreateParamsCorporationBeneficialOwnersProng = "ownership"
	EntityCreateParamsCorporationBeneficialOwnersProngControl   EntityCreateParamsCorporationBeneficialOwnersProng = "control"
)

// IsKnown reports whether EntityCreateParamsCorporationBeneficialOwnersProng is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsCorporationBeneficialOwnersProng) IsKnown() bool {
	switch r {
	case EntityCreateParamsCorporationBeneficialOwnersProngOwnership, EntityCreateParamsCorporationBeneficialOwnersProngControl:
		return true
	}
	return false
}

// EntityCreateParamsCorporationLegalIdentifierCategory the category of the
// legal identifier. If not provided, the default is
// `us_employer_identification_number`.
type EntityCreateParamsCorporationLegalIdentifierCategory string

const (
	EntityCreateParamsCorporationLegalIdentifierCategoryUsEmployerIdentificationNumber EntityCreateParamsCorporationLegalIdentifierCategory = "us_employer_identification_number"
	EntityCreateParamsCorporationLegalIdentifierCategoryOther                          EntityCreateParamsCorporationLegalIdentifierCategory = "other"
)

// IsKnown reports whether EntityCreateParamsCorporationLegalIdentifierCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsCorporationLegalIdentifierCategory) IsKnown() bool {
	switch r {
	case EntityCreateParamsCorporationLegalIdentifierCategoryUsEmployerIdentificationNumber, EntityCreateParamsCorporationLegalIdentifierCategoryOther:
		return true
	}
	return false
}

// EntityCreateParamsCorporationBeneficialOwnershipExemptionReason if the
// entity is exempt from the requirement to submit beneficial owners,
// provide the justification. If a reason is provided, you do not need to
// submit a
// list of beneficial owners.
type EntityCreateParamsCorporationBeneficialOwnershipExemptionReason string

const (
	EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonRegulatedFinancialInstitution EntityCreateParamsCorporationBeneficialOwnershipExemptionReason = "regulated_financial_institution"
	EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonPubliclyTradedCompany         EntityCreateParamsCorporationBeneficialOwnershipExemptionReason = "publicly_traded_company"
	EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonPublicEntity                  EntityCreateParamsCorporationBeneficialOwnershipExemptionReason = "public_entity"
	EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonOther                         EntityCreateParamsCorporationBeneficialOwnershipExemptionReason = "other"
)

// IsKnown reports whether EntityCreateParamsCorporationBeneficialOwnershipExemptionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsCorporationBeneficialOwnershipExemptionReason) IsKnown() bool {
	switch r {
	case EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonRegulatedFinancialInstitution, EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonPubliclyTradedCompany, EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonPublicEntity, EntityCreateParamsCorporationBeneficialOwnershipExemptionReasonOther:
		return true
	}
	return false
}

// EntityCreateParamsGovernmentAuthorityCategory the category of the government
// authority.
type EntityCreateParamsGovernmentAuthorityCategory string

const (
	EntityCreateParamsGovernmentAuthorityCategoryMunicipality    EntityCreateParamsGovernmentAuthorityCategory = "municipality"
	EntityCreateParamsGovernmentAuthorityCategoryStateAgency     EntityCreateParamsGovernmentAuthorityCategory = "state_agency"
	EntityCreateParamsGovernmentAuthorityCategoryStateGovernment EntityCreateParamsGovernmentAuthorityCategory = "state_government"
	EntityCreateParamsGovernmentAuthorityCategoryFederalAgency   EntityCreateParamsGovernmentAuthorityCategory = "federal_agency"
)

// IsKnown reports whether EntityCreateParamsGovernmentAuthorityCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsGovernmentAuthorityCategory) IsKnown() bool {
	switch r {
	case EntityCreateParamsGovernmentAuthorityCategoryMunicipality, EntityCreateParamsGovernmentAuthorityCategoryStateAgency, EntityCreateParamsGovernmentAuthorityCategoryStateGovernment, EntityCreateParamsGovernmentAuthorityCategoryFederalAgency:
		return true
	}
	return false
}

// EntityCreateParamsJointIndividualsIdentificationMethod A method that can be
// used to verify the individual's identity.
type EntityCreateParamsJointIndividualsIdentificationMethod string

const (
	EntityCreateParamsJointIndividualsIdentificationMethodSocialSecurityNumber                   EntityCreateParamsJointIndividualsIdentificationMethod = "social_security_number"
	EntityCreateParamsJointIndividualsIdentificationMethodIndividualTaxpayerIdentificationNumber EntityCreateParamsJointIndividualsIdentificationMethod = "individual_taxpayer_identification_number"
	EntityCreateParamsJointIndividualsIdentificationMethodPassport                               EntityCreateParamsJointIndividualsIdentificationMethod = "passport"
	EntityCreateParamsJointIndividualsIdentificationMethodDriversLicense                         EntityCreateParamsJointIndividualsIdentificationMethod = "drivers_license"
	EntityCreateParamsJointIndividualsIdentificationMethodOther                                  EntityCreateParamsJointIndividualsIdentificationMethod = "other"
)

// IsKnown reports whether EntityCreateParamsJointIndividualsIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsJointIndividualsIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityCreateParamsJointIndividualsIdentificationMethodSocialSecurityNumber, EntityCreateParamsJointIndividualsIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityCreateParamsJointIndividualsIdentificationMethodPassport, EntityCreateParamsJointIndividualsIdentificationMethodDriversLicense, EntityCreateParamsJointIndividualsIdentificationMethodOther:
		return true
	}
	return false
}

// EntityCreateParamsNaturalPersonIdentificationMethod A method that can be
// used to verify the individual's identity.
type EntityCreateParamsNaturalPersonIdentificationMethod string

const (
	EntityCreateParamsNaturalPersonIdentificationMethodSocialSecurityNumber                   EntityCreateParamsNaturalPersonIdentificationMethod = "social_security_number"
	EntityCreateParamsNaturalPersonIdentificationMethodIndividualTaxpayerIdentificationNumber EntityCreateParamsNaturalPersonIdentificationMethod = "individual_taxpayer_identification_number"
	EntityCreateParamsNaturalPersonIdentificationMethodPassport                               EntityCreateParamsNaturalPersonIdentificationMethod = "passport"
	EntityCreateParamsNaturalPersonIdentificationMethodDriversLicense                         EntityCreateParamsNaturalPersonIdentificationMethod = "drivers_license"
	EntityCreateParamsNaturalPersonIdentificationMethodOther                                  EntityCreateParamsNaturalPersonIdentificationMethod = "other"
)

// IsKnown reports whether EntityCreateParamsNaturalPersonIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsNaturalPersonIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityCreateParamsNaturalPersonIdentificationMethodSocialSecurityNumber, EntityCreateParamsNaturalPersonIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityCreateParamsNaturalPersonIdentificationMethodPassport, EntityCreateParamsNaturalPersonIdentificationMethodDriversLicense, EntityCreateParamsNaturalPersonIdentificationMethodOther:
		return true
	}
	return false
}

// EntityCreateParamsRiskRatingRating the rating given to this entity.
type EntityCreateParamsRiskRatingRating string

const (
	EntityCreateParamsRiskRatingRatingLow    EntityCreateParamsRiskRatingRating = "low"
	EntityCreateParamsRiskRatingRatingMedium EntityCreateParamsRiskRatingRating = "medium"
	EntityCreateParamsRiskRatingRatingHigh   EntityCreateParamsRiskRatingRating = "high"
)

// IsKnown reports whether EntityCreateParamsRiskRatingRating is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsRiskRatingRating) IsKnown() bool {
	switch r {
	case EntityCreateParamsRiskRatingRatingLow, EntityCreateParamsRiskRatingRatingMedium, EntityCreateParamsRiskRatingRatingHigh:
		return true
	}
	return false
}

// EntityCreateParamsThirdPartyVerificationVendor the vendor that was used to
// perform the verification.
type EntityCreateParamsThirdPartyVerificationVendor string

const (
	EntityCreateParamsThirdPartyVerificationVendorAlloy   EntityCreateParamsThirdPartyVerificationVendor = "alloy"
	EntityCreateParamsThirdPartyVerificationVendorMiddesk EntityCreateParamsThirdPartyVerificationVendor = "middesk"
	EntityCreateParamsThirdPartyVerificationVendorOscilar EntityCreateParamsThirdPartyVerificationVendor = "oscilar"
	EntityCreateParamsThirdPartyVerificationVendorPersona EntityCreateParamsThirdPartyVerificationVendor = "persona"
	EntityCreateParamsThirdPartyVerificationVendorTaktile EntityCreateParamsThirdPartyVerificationVendor = "taktile"
)

// IsKnown reports whether EntityCreateParamsThirdPartyVerificationVendor is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsThirdPartyVerificationVendor) IsKnown() bool {
	switch r {
	case EntityCreateParamsThirdPartyVerificationVendorAlloy, EntityCreateParamsThirdPartyVerificationVendorMiddesk, EntityCreateParamsThirdPartyVerificationVendorOscilar, EntityCreateParamsThirdPartyVerificationVendorPersona, EntityCreateParamsThirdPartyVerificationVendorTaktile:
		return true
	}
	return false
}

// EntityCreateParamsTrustCategory whether the trust is `revocable` or
// `irrevocable`. Irrevocable trusts require
// their own Employer Identification Number. Revocable trusts require
// information
// about the individual `grantor` who created the trust.
type EntityCreateParamsTrustCategory string

const (
	EntityCreateParamsTrustCategoryRevocable   EntityCreateParamsTrustCategory = "revocable"
	EntityCreateParamsTrustCategoryIrrevocable EntityCreateParamsTrustCategory = "irrevocable"
)

// IsKnown reports whether EntityCreateParamsTrustCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsTrustCategory) IsKnown() bool {
	switch r {
	case EntityCreateParamsTrustCategoryRevocable, EntityCreateParamsTrustCategoryIrrevocable:
		return true
	}
	return false
}

// EntityCreateParamsTrustTrusteesStructure the structure of the trustee.
type EntityCreateParamsTrustTrusteesStructure string

const (
	EntityCreateParamsTrustTrusteesStructureIndividual EntityCreateParamsTrustTrusteesStructure = "individual"
)

// IsKnown reports whether EntityCreateParamsTrustTrusteesStructure is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsTrustTrusteesStructure) IsKnown() bool {
	return r == EntityCreateParamsTrustTrusteesStructureIndividual
}

// EntityCreateParamsTrustTrusteesIndividualIdentificationMethod A method that
// can be used to verify the individual's identity.
type EntityCreateParamsTrustTrusteesIndividualIdentificationMethod string

const (
	EntityCreateParamsTrustTrusteesIndividualIdentificationMethodSocialSecurityNumber                   EntityCreateParamsTrustTrusteesIndividualIdentificationMethod = "social_security_number"
	EntityCreateParamsTrustTrusteesIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber EntityCreateParamsTrustTrusteesIndividualIdentificationMethod = "individual_taxpayer_identification_number"
	EntityCreateParamsTrustTrusteesIndividualIdentificationMethodPassport                               EntityCreateParamsTrustTrusteesIndividualIdentificationMethod = "passport"
	EntityCreateParamsTrustTrusteesIndividualIdentificationMethodDriversLicense                         EntityCreateParamsTrustTrusteesIndividualIdentificationMethod = "drivers_license"
	EntityCreateParamsTrustTrusteesIndividualIdentificationMethodOther                                  EntityCreateParamsTrustTrusteesIndividualIdentificationMethod = "other"
)

// IsKnown reports whether EntityCreateParamsTrustTrusteesIndividualIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsTrustTrusteesIndividualIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityCreateParamsTrustTrusteesIndividualIdentificationMethodSocialSecurityNumber, EntityCreateParamsTrustTrusteesIndividualIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityCreateParamsTrustTrusteesIndividualIdentificationMethodPassport, EntityCreateParamsTrustTrusteesIndividualIdentificationMethodDriversLicense, EntityCreateParamsTrustTrusteesIndividualIdentificationMethodOther:
		return true
	}
	return false
}

// EntityCreateParamsTrustGrantorIdentificationMethod A method that can be used
// to verify the individual's identity.
type EntityCreateParamsTrustGrantorIdentificationMethod string

const (
	EntityCreateParamsTrustGrantorIdentificationMethodSocialSecurityNumber                   EntityCreateParamsTrustGrantorIdentificationMethod = "social_security_number"
	EntityCreateParamsTrustGrantorIdentificationMethodIndividualTaxpayerIdentificationNumber EntityCreateParamsTrustGrantorIdentificationMethod = "individual_taxpayer_identification_number"
	EntityCreateParamsTrustGrantorIdentificationMethodPassport                               EntityCreateParamsTrustGrantorIdentificationMethod = "passport"
	EntityCreateParamsTrustGrantorIdentificationMethodDriversLicense                         EntityCreateParamsTrustGrantorIdentificationMethod = "drivers_license"
	EntityCreateParamsTrustGrantorIdentificationMethodOther                                  EntityCreateParamsTrustGrantorIdentificationMethod = "other"
)

// IsKnown reports whether EntityCreateParamsTrustGrantorIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityCreateParamsTrustGrantorIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityCreateParamsTrustGrantorIdentificationMethodSocialSecurityNumber, EntityCreateParamsTrustGrantorIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityCreateParamsTrustGrantorIdentificationMethodPassport, EntityCreateParamsTrustGrantorIdentificationMethodDriversLicense, EntityCreateParamsTrustGrantorIdentificationMethodOther:
		return true
	}
	return false
}

// EntityUpdateParamsCorporationLegalIdentifierCategory the category of the
// legal identifier.
type EntityUpdateParamsCorporationLegalIdentifierCategory string

const (
	EntityUpdateParamsCorporationLegalIdentifierCategoryUsEmployerIdentificationNumber EntityUpdateParamsCorporationLegalIdentifierCategory = "us_employer_identification_number"
	EntityUpdateParamsCorporationLegalIdentifierCategoryOther                          EntityUpdateParamsCorporationLegalIdentifierCategory = "other"
)

// IsKnown reports whether EntityUpdateParamsCorporationLegalIdentifierCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityUpdateParamsCorporationLegalIdentifierCategory) IsKnown() bool {
	switch r {
	case EntityUpdateParamsCorporationLegalIdentifierCategoryUsEmployerIdentificationNumber, EntityUpdateParamsCorporationLegalIdentifierCategoryOther:
		return true
	}
	return false
}

// EntityUpdateParamsNaturalPersonIdentificationMethod A method that can be
// used to verify the individual's identity.
type EntityUpdateParamsNaturalPersonIdentificationMethod string

const (
	EntityUpdateParamsNaturalPersonIdentificationMethodSocialSecurityNumber                   EntityUpdateParamsNaturalPersonIdentificationMethod = "social_security_number"
	EntityUpdateParamsNaturalPersonIdentificationMethodIndividualTaxpayerIdentificationNumber EntityUpdateParamsNaturalPersonIdentificationMethod = "individual_taxpayer_identification_number"
	EntityUpdateParamsNaturalPersonIdentificationMethodPassport                               EntityUpdateParamsNaturalPersonIdentificationMethod = "passport"
	EntityUpdateParamsNaturalPersonIdentificationMethodDriversLicense                         EntityUpdateParamsNaturalPersonIdentificationMethod = "drivers_license"
	EntityUpdateParamsNaturalPersonIdentificationMethodOther                                  EntityUpdateParamsNaturalPersonIdentificationMethod = "other"
)

// IsKnown reports whether EntityUpdateParamsNaturalPersonIdentificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityUpdateParamsNaturalPersonIdentificationMethod) IsKnown() bool {
	switch r {
	case EntityUpdateParamsNaturalPersonIdentificationMethodSocialSecurityNumber, EntityUpdateParamsNaturalPersonIdentificationMethodIndividualTaxpayerIdentificationNumber, EntityUpdateParamsNaturalPersonIdentificationMethodPassport, EntityUpdateParamsNaturalPersonIdentificationMethodDriversLicense, EntityUpdateParamsNaturalPersonIdentificationMethodOther:
		return true
	}
	return false
}

// EntityUpdateParamsRiskRatingRating the rating given to this entity.
type EntityUpdateParamsRiskRatingRating string

const (
	EntityUpdateParamsRiskRatingRatingLow    EntityUpdateParamsRiskRatingRating = "low"
	EntityUpdateParamsRiskRatingRatingMedium EntityUpdateParamsRiskRatingRating = "medium"
	EntityUpdateParamsRiskRatingRatingHigh   EntityUpdateParamsRiskRatingRating = "high"
)

// IsKnown reports whether EntityUpdateParamsRiskRatingRating is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityUpdateParamsRiskRatingRating) IsKnown() bool {
	switch r {
	case EntityUpdateParamsRiskRatingRatingLow, EntityUpdateParamsRiskRatingRatingMedium, EntityUpdateParamsRiskRatingRatingHigh:
		return true
	}
	return false
}

// EntityUpdateParamsThirdPartyVerificationVendor the vendor that was used to
// perform the verification.
type EntityUpdateParamsThirdPartyVerificationVendor string

const (
	EntityUpdateParamsThirdPartyVerificationVendorAlloy   EntityUpdateParamsThirdPartyVerificationVendor = "alloy"
	EntityUpdateParamsThirdPartyVerificationVendorMiddesk EntityUpdateParamsThirdPartyVerificationVendor = "middesk"
	EntityUpdateParamsThirdPartyVerificationVendorOscilar EntityUpdateParamsThirdPartyVerificationVendor = "oscilar"
	EntityUpdateParamsThirdPartyVerificationVendorPersona EntityUpdateParamsThirdPartyVerificationVendor = "persona"
	EntityUpdateParamsThirdPartyVerificationVendorTaktile EntityUpdateParamsThirdPartyVerificationVendor = "taktile"
)

// IsKnown reports whether EntityUpdateParamsThirdPartyVerificationVendor is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityUpdateParamsThirdPartyVerificationVendor) IsKnown() bool {
	switch r {
	case EntityUpdateParamsThirdPartyVerificationVendorAlloy, EntityUpdateParamsThirdPartyVerificationVendorMiddesk, EntityUpdateParamsThirdPartyVerificationVendorOscilar, EntityUpdateParamsThirdPartyVerificationVendorPersona, EntityUpdateParamsThirdPartyVerificationVendorTaktile:
		return true
	}
	return false
}

// EntityListParamsStatusIn models an Increase API object.
type EntityListParamsStatusIn string

const (
	EntityListParamsStatusInActive   EntityListParamsStatusIn = "active"
	EntityListParamsStatusInArchived EntityListParamsStatusIn = "archived"
	EntityListParamsStatusInDisabled EntityListParamsStatusIn = "disabled"
)

// IsKnown reports whether EntityListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityListParamsStatusIn) IsKnown() bool {
	switch r {
	case EntityListParamsStatusInActive, EntityListParamsStatusInArchived, EntityListParamsStatusInDisabled:
		return true
	}
	return false
}

// EntityListParamsValidationStatusIn models an Increase API object.
type EntityListParamsValidationStatusIn string

const (
	EntityListParamsValidationStatusInPending EntityListParamsValidationStatusIn = "pending"
	EntityListParamsValidationStatusInValid   EntityListParamsValidationStatusIn = "valid"
	EntityListParamsValidationStatusInInvalid EntityListParamsValidationStatusIn = "invalid"
)

// IsKnown reports whether EntityListParamsValidationStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityListParamsValidationStatusIn) IsKnown() bool {
	switch r {
	case EntityListParamsValidationStatusInPending, EntityListParamsValidationStatusInValid, EntityListParamsValidationStatusInInvalid:
		return true
	}
	return false
}
