// This file models Increase API resources and requests for the
// CardPurchaseSupplementService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CardPurchaseSupplement additional information about a card purchase (e.g.,
// settlement or refund), such
// as level 3 line item data.
type CardPurchaseSupplement struct {
	// The Card Purchase Supplement identifier.
	ID string `json:"id"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID *string `json:"card_payment_id"`
	// Invoice-level information about the payment.
	Invoice *CardPurchaseSupplementInvoice `json:"invoice"`
	// Line item information, such as individual products purchased.
	LineItems []CardPurchaseSupplementLineItem `json:"line_items"`
	// Shipping information for the purchase.
	Shipping *CardPurchaseSupplementShipping `json:"shipping"`
	// The ID of the transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_purchase_supplement`.
	Type CardPurchaseSupplementType `json:"type"`
}

// CardPurchaseSupplementInvoice invoice-level information about the payment.
type CardPurchaseSupplementInvoice struct {
	// Discount given to cardholder.
	DiscountAmount *int64 `json:"discount_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// discount.
	DiscountCurrency *string `json:"discount_currency"`
	// Indicates how the merchant applied the discount.
	DiscountTreatmentCode *CardPurchaseSupplementInvoiceDiscountTreatmentCode `json:"discount_treatment_code"`
	// Amount of duty taxes.
	DutyTaxAmount *int64 `json:"duty_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the duty
	// tax.
	DutyTaxCurrency *string `json:"duty_tax_currency"`
	// Date the order was taken.
	OrderDate *time.Time `json:"order_date"`
	// The shipping cost.
	ShippingAmount *int64 `json:"shipping_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the shipping
	// cost.
	ShippingCurrency *string `json:"shipping_currency"`
	// Country code of the shipping destination.
	ShippingDestinationCountryCode *string `json:"shipping_destination_country_code"`
	// Postal code of the shipping destination.
	ShippingDestinationPostalCode *string `json:"shipping_destination_postal_code"`
	// Postal code of the location being shipped from.
	ShippingSourcePostalCode *string `json:"shipping_source_postal_code"`
	// Taxes paid for freight and shipping.
	ShippingTaxAmount *int64 `json:"shipping_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the shipping
	// tax.
	ShippingTaxCurrency *string `json:"shipping_tax_currency"`
	// Tax rate for freight and shipping.
	ShippingTaxRate *string `json:"shipping_tax_rate"`
	// Indicates how the merchant applied taxes.
	TaxTreatments *CardPurchaseSupplementInvoiceTaxTreatments `json:"tax_treatments"`
	// Value added tax invoice reference number.
	UniqueValueAddedTaxInvoiceReference *string `json:"unique_value_added_tax_invoice_reference"`
}

// CardPurchaseSupplementLineItem models an Increase API object.
type CardPurchaseSupplementLineItem struct {
	// The Card Purchase Supplement Line Item identifier.
	ID string `json:"id"`
	// Indicates the type of line item.
	DetailIndicator *CardPurchaseSupplementLineItemsDetailIndicator `json:"detail_indicator"`
	// Discount amount for this specific line item.
	DiscountAmount *int64 `json:"discount_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// discount.
	DiscountCurrency *string `json:"discount_currency"`
	// Indicates how the merchant applied the discount for this specific line item.
	DiscountTreatmentCode *CardPurchaseSupplementLineItemsDiscountTreatmentCode `json:"discount_treatment_code"`
	// Code used to categorize the purchase item.
	ItemCommodityCode *string `json:"item_commodity_code"`
	// Description of the purchase item.
	ItemDescriptor *string `json:"item_descriptor"`
	// The number of units of the product being purchased.
	ItemQuantity *string `json:"item_quantity"`
	// Code used to categorize the product being purchased.
	ProductCode *string `json:"product_code"`
	// Sales tax amount for this line item.
	SalesTaxAmount *int64 `json:"sales_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the sales
	// tax
	// assessed.
	SalesTaxCurrency *string `json:"sales_tax_currency"`
	// Sales tax rate for this line item.
	SalesTaxRate *string `json:"sales_tax_rate"`
	// Total amount of all line items.
	TotalAmount *int64 `json:"total_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total
	// amount.
	TotalAmountCurrency *string `json:"total_amount_currency"`
	// Cost of line item per unit of measure, in major units.
	UnitCost *string `json:"unit_cost"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the unit
	// cost.
	UnitCostCurrency *string `json:"unit_cost_currency"`
	// Code indicating unit of measure (gallons, etc.).
	UnitOfMeasureCode *string `json:"unit_of_measure_code"`
}

// CardPurchaseSupplementShipping shipping information for the purchase.
type CardPurchaseSupplementShipping struct {
	// The customer reference number.
	CustomerReferenceNumber *string `json:"customer_reference_number"`
	// Address of the destination.
	DestinationAddress *string `json:"destination_address"`
	// Country code of the destination.
	DestinationCountryCode *string `json:"destination_country_code"`
	// Postal code of the destination.
	DestinationPostalCode *string `json:"destination_postal_code"`
	// Name of the receiver at the destination.
	DestinationReceiverName *string `json:"destination_receiver_name"`
	// Discount amount for the shipment.
	DiscountAmount *int64 `json:"discount_amount"`
	// Net shipping amount.
	NetAmount *int64 `json:"net_amount"`
	// Number of packages shipped.
	NumberOfPackages *int64 `json:"number_of_packages"`
	// Address of the origin.
	OriginAddress *string `json:"origin_address"`
	// Country code of the origin.
	OriginCountryCode *string `json:"origin_country_code"`
	// Postal code of the origin.
	OriginPostalCode *string `json:"origin_postal_code"`
	// Name of the sender at the origin.
	OriginSenderName *string `json:"origin_sender_name"`
	// Date the shipment should be picked up.
	PickUpDate *time.Time `json:"pick_up_date"`
	// Description of the shipping service.
	ServiceDescription *string `json:"service_description"`
	// Service level code for the shipment.
	ServiceLevelCode *string `json:"service_level_code"`
	// Name of the shipping courier.
	ShippingCourierName *string `json:"shipping_courier_name"`
	// Tax amount for the shipment.
	TaxAmount *int64 `json:"tax_amount"`
	// Tracking number for the shipment.
	TrackingNumber *string `json:"tracking_number"`
	// Unit of measure for the shipment weight.
	UnitOfMeasure *string `json:"unit_of_measure"`
	// Weight of the shipment.
	Weight *string `json:"weight"`
}

// CardPurchaseSupplementListParams models an Increase API object.
type CardPurchaseSupplementListParams struct {
	// Filter Card Purchase Supplements to ones belonging to the specified Card
	// Payment.
	CardPaymentID *string                                    `json:"card_payment_id,omitempty"`
	CreatedAt     *CardPurchaseSupplementListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// CardPurchaseSupplementListParamsCreatedAt models an Increase API object.
type CardPurchaseSupplementListParamsCreatedAt struct {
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

// CardPurchaseSupplementInvoiceDiscountTreatmentCode indicates how the
// merchant applied the discount.
type CardPurchaseSupplementInvoiceDiscountTreatmentCode string

const (
	CardPurchaseSupplementInvoiceDiscountTreatmentCodeNoInvoiceLevelDiscountProvided          CardPurchaseSupplementInvoiceDiscountTreatmentCode = "no_invoice_level_discount_provided"
	CardPurchaseSupplementInvoiceDiscountTreatmentCodeTaxCalculatedOnPostDiscountInvoiceTotal CardPurchaseSupplementInvoiceDiscountTreatmentCode = "tax_calculated_on_post_discount_invoice_total"
	CardPurchaseSupplementInvoiceDiscountTreatmentCodeTaxCalculatedOnPreDiscountInvoiceTotal  CardPurchaseSupplementInvoiceDiscountTreatmentCode = "tax_calculated_on_pre_discount_invoice_total"
)

// IsKnown reports whether CardPurchaseSupplementInvoiceDiscountTreatmentCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPurchaseSupplementInvoiceDiscountTreatmentCode) IsKnown() bool {
	switch r {
	case CardPurchaseSupplementInvoiceDiscountTreatmentCodeNoInvoiceLevelDiscountProvided, CardPurchaseSupplementInvoiceDiscountTreatmentCodeTaxCalculatedOnPostDiscountInvoiceTotal, CardPurchaseSupplementInvoiceDiscountTreatmentCodeTaxCalculatedOnPreDiscountInvoiceTotal:
		return true
	}
	return false
}

// CardPurchaseSupplementInvoiceTaxTreatments indicates how the merchant
// applied taxes.
type CardPurchaseSupplementInvoiceTaxTreatments string

const (
	CardPurchaseSupplementInvoiceTaxTreatmentsNoTaxApplies            CardPurchaseSupplementInvoiceTaxTreatments = "no_tax_applies"
	CardPurchaseSupplementInvoiceTaxTreatmentsNetPriceLineItemLevel   CardPurchaseSupplementInvoiceTaxTreatments = "net_price_line_item_level"
	CardPurchaseSupplementInvoiceTaxTreatmentsNetPriceInvoiceLevel    CardPurchaseSupplementInvoiceTaxTreatments = "net_price_invoice_level"
	CardPurchaseSupplementInvoiceTaxTreatmentsGrossPriceLineItemLevel CardPurchaseSupplementInvoiceTaxTreatments = "gross_price_line_item_level"
	CardPurchaseSupplementInvoiceTaxTreatmentsGrossPriceInvoiceLevel  CardPurchaseSupplementInvoiceTaxTreatments = "gross_price_invoice_level"
)

// IsKnown reports whether CardPurchaseSupplementInvoiceTaxTreatments is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPurchaseSupplementInvoiceTaxTreatments) IsKnown() bool {
	switch r {
	case CardPurchaseSupplementInvoiceTaxTreatmentsNoTaxApplies, CardPurchaseSupplementInvoiceTaxTreatmentsNetPriceLineItemLevel, CardPurchaseSupplementInvoiceTaxTreatmentsNetPriceInvoiceLevel, CardPurchaseSupplementInvoiceTaxTreatmentsGrossPriceLineItemLevel, CardPurchaseSupplementInvoiceTaxTreatmentsGrossPriceInvoiceLevel:
		return true
	}
	return false
}

// CardPurchaseSupplementLineItemsDetailIndicator indicates the type of line
// item.
type CardPurchaseSupplementLineItemsDetailIndicator string

const (
	CardPurchaseSupplementLineItemsDetailIndicatorNormal  CardPurchaseSupplementLineItemsDetailIndicator = "normal"
	CardPurchaseSupplementLineItemsDetailIndicatorCredit  CardPurchaseSupplementLineItemsDetailIndicator = "credit"
	CardPurchaseSupplementLineItemsDetailIndicatorPayment CardPurchaseSupplementLineItemsDetailIndicator = "payment"
)

// IsKnown reports whether CardPurchaseSupplementLineItemsDetailIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPurchaseSupplementLineItemsDetailIndicator) IsKnown() bool {
	switch r {
	case CardPurchaseSupplementLineItemsDetailIndicatorNormal, CardPurchaseSupplementLineItemsDetailIndicatorCredit, CardPurchaseSupplementLineItemsDetailIndicatorPayment:
		return true
	}
	return false
}

// CardPurchaseSupplementLineItemsDiscountTreatmentCode indicates how the
// merchant applied the discount for this specific line item.
type CardPurchaseSupplementLineItemsDiscountTreatmentCode string

const (
	CardPurchaseSupplementLineItemsDiscountTreatmentCodeNoLineItemLevelDiscountProvided          CardPurchaseSupplementLineItemsDiscountTreatmentCode = "no_line_item_level_discount_provided"
	CardPurchaseSupplementLineItemsDiscountTreatmentCodeTaxCalculatedOnPostDiscountLineItemTotal CardPurchaseSupplementLineItemsDiscountTreatmentCode = "tax_calculated_on_post_discount_line_item_total"
	CardPurchaseSupplementLineItemsDiscountTreatmentCodeTaxCalculatedOnPreDiscountLineItemTotal  CardPurchaseSupplementLineItemsDiscountTreatmentCode = "tax_calculated_on_pre_discount_line_item_total"
)

// IsKnown reports whether CardPurchaseSupplementLineItemsDiscountTreatmentCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPurchaseSupplementLineItemsDiscountTreatmentCode) IsKnown() bool {
	switch r {
	case CardPurchaseSupplementLineItemsDiscountTreatmentCodeNoLineItemLevelDiscountProvided, CardPurchaseSupplementLineItemsDiscountTreatmentCodeTaxCalculatedOnPostDiscountLineItemTotal, CardPurchaseSupplementLineItemsDiscountTreatmentCodeTaxCalculatedOnPreDiscountLineItemTotal:
		return true
	}
	return false
}

// CardPurchaseSupplementType A constant representing the object's type. For
// this resource it will always be
// `card_purchase_supplement`.
type CardPurchaseSupplementType string

const (
	CardPurchaseSupplementTypeCardPurchaseSupplement CardPurchaseSupplementType = "card_purchase_supplement"
)

// IsKnown reports whether CardPurchaseSupplementType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPurchaseSupplementType) IsKnown() bool {
	return r == CardPurchaseSupplementTypeCardPurchaseSupplement
}
