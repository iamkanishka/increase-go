// This file models Increase API resources and requests for the
// SimulationCardPurchaseSupplementService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// SimulationCardPurchaseSupplementCreateParams models an Increase API object.
type SimulationCardPurchaseSupplementCreateParams struct {
	// The identifier of the Transaction to create a Card Purchase Supplement for.
	// The
	// Transaction must have a source of type `card_settlement`.
	TransactionID string `json:"transaction_id"`
	// Invoice-level information about the payment.
	Invoice *SimulationCardPurchaseSupplementCreateParamsInvoice `json:"invoice,omitempty"`
	// Line item information, such as individual products purchased.
	LineItems []SimulationCardPurchaseSupplementCreateParamsLineItem `json:"line_items,omitempty"`
}

// SimulationCardPurchaseSupplementCreateParamsInvoice invoice-level
// information about the payment.
type SimulationCardPurchaseSupplementCreateParamsInvoice struct {
	// Discount given to cardholder.
	DiscountAmount *int64 `json:"discount_amount,omitempty"`
	// Amount of duty taxes.
	DutyTaxAmount *int64 `json:"duty_tax_amount,omitempty"`
	// Date the order was taken.
	OrderDate *time.Time `json:"order_date,omitempty"`
	// The shipping cost.
	ShippingAmount *int64 `json:"shipping_amount,omitempty"`
	// Country code of the shipping destination.
	ShippingDestinationCountryCode *string `json:"shipping_destination_country_code,omitempty"`
	// Postal code of the shipping destination.
	ShippingDestinationPostalCode *string `json:"shipping_destination_postal_code,omitempty"`
	// Postal code of the location being shipped from.
	ShippingSourcePostalCode *string `json:"shipping_source_postal_code,omitempty"`
	// Taxes paid for freight and shipping.
	ShippingTaxAmount *int64 `json:"shipping_tax_amount,omitempty"`
	// Tax rate for freight and shipping.
	ShippingTaxRate *string `json:"shipping_tax_rate,omitempty"`
	// Value added tax invoice reference number.
	UniqueValueAddedTaxInvoiceReference *string `json:"unique_value_added_tax_invoice_reference,omitempty"`
}

// SimulationCardPurchaseSupplementCreateParamsLineItem models an Increase API
// object.
type SimulationCardPurchaseSupplementCreateParamsLineItem struct {
	// Discount amount for this specific line item.
	DiscountAmount *int64 `json:"discount_amount,omitempty"`
	// Code used to categorize the purchase item.
	ItemCommodityCode *string `json:"item_commodity_code,omitempty"`
	// Description of the purchase item.
	ItemDescriptor *string `json:"item_descriptor,omitempty"`
	// The number of units of the product being purchased.
	ItemQuantity *string `json:"item_quantity,omitempty"`
	// Code used to categorize the product being purchased.
	ProductCode *string `json:"product_code,omitempty"`
	// Sales tax amount for this line item.
	SalesTaxAmount *int64 `json:"sales_tax_amount,omitempty"`
	// Sales tax rate for this line item.
	SalesTaxRate *string `json:"sales_tax_rate,omitempty"`
	// Total amount of all line items.
	TotalAmount *int64 `json:"total_amount,omitempty"`
	// Cost of line item per unit of measure, in major units.
	UnitCost *string `json:"unit_cost,omitempty"`
	// Code indicating unit of measure (gallons, etc.).
	UnitOfMeasureCode *string `json:"unit_of_measure_code,omitempty"`
}
