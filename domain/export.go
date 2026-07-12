// This file models Increase API resources and requests for the
// ExportService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Export exports are generated files. Some exports can contain a lot of data,
// like a CSV
// of your transactions. Others can be a single document, like a tax form.
// Since
// they can take a while, they are generated asynchronously. We send a webhook
// when
// they are ready. For more information, please read our
// [Exports documentation](https://increase.com/documentation/exports).
type Export struct {
	// The Export identifier.
	ID string `json:"id"`
	// Details of the account statement BAI2 export. This field will be present
	// when
	// the `category` is equal to `account_statement_bai2`.
	AccountStatementBai2 *ExportAccountStatementBai2 `json:"account_statement_bai2"`
	// Details of the account statement OFX export. This field will be present when
	// the
	// `category` is equal to `account_statement_ofx`.
	AccountStatementOfx *ExportAccountStatementOfx `json:"account_statement_ofx"`
	// Details of the account verification letter export. This field will be
	// present
	// when the `category` is equal to `account_verification_letter`.
	AccountVerificationLetter *ExportAccountVerificationLetter `json:"account_verification_letter"`
	// Details of the balance CSV export. This field will be present when the
	// `category` is equal to `balance_csv`.
	BalanceCsv *ExportBalanceCsv `json:"balance_csv"`
	// Details of the bookkeeping account balance CSV export. This field will be
	// present when the `category` is equal to `bookkeeping_account_balance_csv`.
	BookkeepingAccountBalanceCsv *ExportBookkeepingAccountBalanceCsv `json:"bookkeeping_account_balance_csv"`
	// The category of the Export. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle that gracefully.
	Category ExportCategory `json:"category"`
	// The time the Export was created.
	CreatedAt time.Time `json:"created_at"`
	// Details of the daily account balance CSV export. This field will be present
	// when
	// the `category` is equal to `daily_account_balance_csv`.
	DailyAccountBalanceCsv *ExportDailyAccountBalanceCsv `json:"daily_account_balance_csv"`
	// Details of the dashboard table CSV export. This field will be present when
	// the
	// `category` is equal to `dashboard_table_csv`.
	DashboardTableCsv *ExportDashboardTableCsv `json:"dashboard_table_csv"`
	// Details of the entity CSV export. This field will be present when the
	// `category`
	// is equal to `entity_csv`.
	EntityCsv *ExportEntityCsv `json:"entity_csv"`
	// Details of the fee CSV export. This field will be present when the
	// `category` is
	// equal to `fee_csv`.
	FeeCsv *ExportFeeCsv `json:"fee_csv"`
	// Details of the Form 1099-INT export. This field will be present when the
	// `category` is equal to `form_1099_int`.
	Form1099Int *ExportForm1099Int `json:"form_1099_int"`
	// Details of the Form 1099-MISC export. This field will be present when the
	// `category` is equal to `form_1099_misc`.
	Form1099Misc *ExportForm1099Misc `json:"form_1099_misc"`
	// Details of the funding instructions export. This field will be present when
	// the
	// `category` is equal to `funding_instructions`.
	FundingInstructions *ExportFundingInstructions `json:"funding_instructions"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The result of the Export. This will be present when the Export's status
	// transitions to `complete`.
	Result *ExportResult `json:"result"`
	// The status of the Export.
	Status ExportStatus `json:"status"`
	// Details of the transaction CSV export. This field will be present when the
	// `category` is equal to `transaction_csv`.
	TransactionCsv *ExportTransactionCsv `json:"transaction_csv"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `export`.
	Type ExportType `json:"type"`
	// Details of the vendor CSV export. This field will be present when the
	// `category`
	// is equal to `vendor_csv`.
	VendorCsv *ExportVendorCsv `json:"vendor_csv"`
	// Details of the voided check export. This field will be present when the
	// `category` is equal to `voided_check`.
	VoidedCheck *ExportVoidedCheck `json:"voided_check"`
}

// ExportAccountStatementBai2 details of the account statement BAI2 export.
// This field will be present when
// the `category` is equal to `account_statement_bai2`.
type ExportAccountStatementBai2 struct {
	// Filter results by Account.
	AccountID *string `json:"account_id"`
	// The date for which to retrieve the balance.
	EffectiveDate *time.Time `json:"effective_date"`
	// Filter results by Program.
	ProgramID *string `json:"program_id"`
}

// ExportAccountStatementOfx details of the account statement OFX export. This
// field will be present when the
// `category` is equal to `account_statement_ofx`.
type ExportAccountStatementOfx struct {
	// The Account to create a statement for.
	AccountID string `json:"account_id"`
	// Filter transactions by their created date.
	CreatedAt *ExportAccountStatementOfxCreatedAt `json:"created_at"`
}

// ExportAccountStatementOfxCreatedAt filter transactions by their created
// date.
type ExportAccountStatementOfxCreatedAt struct {
	// Filter results to transactions created before this time.
	Before *time.Time `json:"before"`
	// Filter results to transactions created on or after this time.
	OnOrAfter *time.Time `json:"on_or_after"`
}

// ExportAccountVerificationLetter details of the account verification letter
// export. This field will be present
// when the `category` is equal to `account_verification_letter`.
type ExportAccountVerificationLetter struct {
	// The Account Number to create a letter for.
	AccountNumberID string `json:"account_number_id"`
	// The date of the balance to include in the letter.
	BalanceDate *time.Time `json:"balance_date"`
}

// ExportBalanceCsv details of the balance CSV export. This field will be
// present when the
// `category` is equal to `balance_csv`.
type ExportBalanceCsv struct {
	// Filter results by Account.
	AccountID *string `json:"account_id"`
	// Filter balances by their created date.
	CreatedAt *ExportBalanceCsvCreatedAt `json:"created_at"`
}

// ExportBalanceCsvCreatedAt filter balances by their created date.
type ExportBalanceCsvCreatedAt struct {
	// Filter balances created after this time.
	After *time.Time `json:"after"`
	// Filter balances created before this time.
	Before *time.Time `json:"before"`
}

// ExportBookkeepingAccountBalanceCsv details of the bookkeeping account
// balance CSV export. This field will be
// present when the `category` is equal to `bookkeeping_account_balance_csv`.
type ExportBookkeepingAccountBalanceCsv struct {
	// Filter results by Bookkeeping Account.
	BookkeepingAccountID *string `json:"bookkeeping_account_id"`
	// Filter balances to those on or after this date.
	OnOrAfterDate *time.Time `json:"on_or_after_date"`
	// Filter balances to those on or before this date.
	OnOrBeforeDate *time.Time `json:"on_or_before_date"`
}

// ExportDailyAccountBalanceCsv details of the daily account balance CSV
// export. This field will be present when
// the `category` is equal to `daily_account_balance_csv`.
type ExportDailyAccountBalanceCsv struct {
	// Filter results by Account.
	AccountID *string `json:"account_id"`
	// Filter balances on or after this date.
	OnOrAfterDate *time.Time `json:"on_or_after_date"`
	// Filter balances on or before this date.
	OnOrBeforeDate *time.Time `json:"on_or_before_date"`
}

// ExportDashboardTableCsv details of the dashboard table CSV export. This
// field will be present when the
// `category` is equal to `dashboard_table_csv`.
type ExportDashboardTableCsv struct {
}

// ExportEntityCsv details of the entity CSV export. This field will be present
// when the `category`
// is equal to `entity_csv`.
type ExportEntityCsv struct {
}

// ExportFeeCsv details of the fee CSV export. This field will be present when
// the `category` is
// equal to `fee_csv`.
type ExportFeeCsv struct {
	// Filter fees by their created date. The time range must not include any fees
	// that
	// are part of an open fee statement.
	CreatedAt *ExportFeeCsvCreatedAt `json:"created_at"`
}

// ExportFeeCsvCreatedAt filter fees by their created date. The time range must
// not include any fees that
// are part of an open fee statement.
type ExportFeeCsvCreatedAt struct {
	// Filter fees created after this time.
	After *time.Time `json:"after"`
	// Filter fees created before this time.
	Before *time.Time `json:"before"`
	// Filter fees created on or after this time.
	OnOrAfter *time.Time `json:"on_or_after"`
	// Filter fees created on or before this time.
	OnOrBefore *time.Time `json:"on_or_before"`
}

// ExportForm1099Int details of the Form 1099-INT export. This field will be
// present when the
// `category` is equal to `form_1099_int`.
type ExportForm1099Int struct {
	// The Account the tax form is for.
	AccountID string `json:"account_id"`
	// Whether the tax form is a corrected form.
	Corrected bool `json:"corrected"`
	// A description of the tax form.
	Description string `json:"description"`
	// The tax year for the tax form.
	Year int64 `json:"year"`
}

// ExportForm1099Misc details of the Form 1099-MISC export. This field will be
// present when the
// `category` is equal to `form_1099_misc`.
type ExportForm1099Misc struct {
	// The Account the tax form is for.
	AccountID string `json:"account_id"`
	// Whether the tax form is a corrected form.
	Corrected bool `json:"corrected"`
	// The tax year for the tax form.
	Year int64 `json:"year"`
}

// ExportFundingInstructions details of the funding instructions export. This
// field will be present when the
// `category` is equal to `funding_instructions`.
type ExportFundingInstructions struct {
	// The Account Number to create funding instructions for.
	AccountNumberID string `json:"account_number_id"`
}

// ExportResult the result of the Export. This will be present when the
// Export's status
// transitions to `complete`.
type ExportResult struct {
	// The File containing the contents of the Export.
	FileID string `json:"file_id"`
}

// ExportTransactionCsv details of the transaction CSV export. This field will
// be present when the
// `category` is equal to `transaction_csv`.
type ExportTransactionCsv struct {
	// Filter results by Account.
	AccountID *string `json:"account_id"`
	// Filter transactions by their created date.
	CreatedAt *ExportTransactionCsvCreatedAt `json:"created_at"`
}

// ExportTransactionCsvCreatedAt filter transactions by their created date.
type ExportTransactionCsvCreatedAt struct {
	// Filter transactions created after this time.
	After *time.Time `json:"after"`
	// Filter transactions created before this time.
	Before *time.Time `json:"before"`
}

// ExportVendorCsv details of the vendor CSV export. This field will be present
// when the `category`
// is equal to `vendor_csv`.
type ExportVendorCsv struct {
}

// ExportVoidedCheck details of the voided check export. This field will be
// present when the
// `category` is equal to `voided_check`.
type ExportVoidedCheck struct {
	// The Account Number for the voided check.
	AccountNumberID string `json:"account_number_id"`
	// The payer information printed on the check.
	Payer []ExportVoidedCheckPayer `json:"payer"`
}

// ExportVoidedCheckPayer models an Increase API object.
type ExportVoidedCheckPayer struct {
	// The contents of the line.
	Line string `json:"line"`
}

// ExportCreateParams models an Increase API object.
type ExportCreateParams struct {
	// The type of Export to create.
	Category ExportCreateParamsCategory `json:"category"`
	// Options for the created export. Required if `category` is equal to
	// `account_statement_bai2`.
	AccountStatementBai2 *ExportCreateParamsAccountStatementBai2 `json:"account_statement_bai2,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `account_statement_ofx`.
	AccountStatementOfx *ExportCreateParamsAccountStatementOfx `json:"account_statement_ofx,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `account_verification_letter`.
	AccountVerificationLetter *ExportCreateParamsAccountVerificationLetter `json:"account_verification_letter,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `bookkeeping_account_balance_csv`.
	BookkeepingAccountBalanceCsv *ExportCreateParamsBookkeepingAccountBalanceCsv `json:"bookkeeping_account_balance_csv,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `daily_account_balance_csv`.
	DailyAccountBalanceCsv *ExportCreateParamsDailyAccountBalanceCsv `json:"daily_account_balance_csv,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `entity_csv`.
	EntityCsv *ExportCreateParamsEntityCsv `json:"entity_csv,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `fee_csv`.
	FeeCsv *ExportCreateParamsFeeCsv `json:"fee_csv,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `funding_instructions`.
	FundingInstructions *ExportCreateParamsFundingInstructions `json:"funding_instructions,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `transaction_csv`.
	TransactionCsv *ExportCreateParamsTransactionCsv `json:"transaction_csv,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `vendor_csv`.
	VendorCsv *ExportCreateParamsVendorCsv `json:"vendor_csv,omitempty"`
	// Options for the created export. Required if `category` is equal to
	// `voided_check`.
	VoidedCheck *ExportCreateParamsVoidedCheck `json:"voided_check,omitempty"`
}

// ExportCreateParamsAccountStatementBai2 options for the created export.
// Required if `category` is equal to
// `account_statement_bai2`.
type ExportCreateParamsAccountStatementBai2 struct {
	// The Account to create a BAI2 report for. If not provided, all open accounts
	// will
	// be included.
	AccountID *string `json:"account_id,omitempty"`
	// The date to create a BAI2 report for. If not provided, the current date will
	// be
	// used. The timezone is UTC. If the current date is used, the report will
	// include
	// intraday balances, otherwise it will include end-of-day balances for the
	// provided date.
	EffectiveDate *time.Time `json:"effective_date,omitempty"`
	// The Program to create a BAI2 report for. If not provided, all open accounts
	// will
	// be included.
	ProgramID *string `json:"program_id,omitempty"`
}

// ExportCreateParamsAccountStatementOfx options for the created export.
// Required if `category` is equal to
// `account_statement_ofx`.
type ExportCreateParamsAccountStatementOfx struct {
	// The Account to create a statement for.
	AccountID string `json:"account_id"`
	// Filter transactions by their created date.
	CreatedAt *ExportCreateParamsAccountStatementOfxCreatedAt `json:"created_at,omitempty"`
}

// ExportCreateParamsAccountStatementOfxCreatedAt filter transactions by their
// created date.
type ExportCreateParamsAccountStatementOfxCreatedAt struct {
	// Filter results to transactions created before this time.
	Before *time.Time `json:"before,omitempty"`
	// Filter results to transactions created on or after this time.
	OnOrAfter *time.Time `json:"on_or_after,omitempty"`
}

// ExportCreateParamsAccountVerificationLetter options for the created export.
// Required if `category` is equal to
// `account_verification_letter`.
type ExportCreateParamsAccountVerificationLetter struct {
	// The Account Number to create a letter for.
	AccountNumberID string `json:"account_number_id"`
	// The date of the balance to include in the letter. Defaults to the current
	// date.
	BalanceDate *time.Time `json:"balance_date,omitempty"`
}

// ExportCreateParamsBookkeepingAccountBalanceCsv options for the created
// export. Required if `category` is equal to
// `bookkeeping_account_balance_csv`.
type ExportCreateParamsBookkeepingAccountBalanceCsv struct {
	// Filter exported Bookkeeping Account Balances to the specified Bookkeeping
	// Account.
	BookkeepingAccountID *string `json:"bookkeeping_account_id,omitempty"`
	// Filter exported Balances to those on or after this date.
	OnOrAfterDate *time.Time `json:"on_or_after_date,omitempty"`
	// Filter exported Balances to those on or before this date.
	OnOrBeforeDate *time.Time `json:"on_or_before_date,omitempty"`
}

// ExportCreateParamsDailyAccountBalanceCsv options for the created export.
// Required if `category` is equal to
// `daily_account_balance_csv`.
type ExportCreateParamsDailyAccountBalanceCsv struct {
	// Filter exported Balances to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter exported Balances to those on or after this date.
	OnOrAfterDate *time.Time `json:"on_or_after_date,omitempty"`
	// Filter exported Balances to those on or before this date.
	OnOrBeforeDate *time.Time `json:"on_or_before_date,omitempty"`
}

// ExportCreateParamsEntityCsv options for the created export. Required if
// `category` is equal to `entity_csv`.
type ExportCreateParamsEntityCsv struct {
}

// ExportCreateParamsFeeCsv options for the created export. Required if
// `category` is equal to `fee_csv`.
type ExportCreateParamsFeeCsv struct {
	// Filter results by time range on the `created_at` attribute.
	CreatedAt *ExportCreateParamsFeeCsvCreatedAt `json:"created_at,omitempty"`
	// Filter exported Fees to the specified Program.
	ProgramID *string `json:"program_id,omitempty"`
}

// ExportCreateParamsFeeCsvCreatedAt filter results by time range on the
// `created_at` attribute.
type ExportCreateParamsFeeCsvCreatedAt struct {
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

// ExportCreateParamsFundingInstructions options for the created export.
// Required if `category` is equal to
// `funding_instructions`.
type ExportCreateParamsFundingInstructions struct {
	// The Account Number to create funding instructions for.
	AccountNumberID string `json:"account_number_id"`
}

// ExportCreateParamsTransactionCsv options for the created export. Required if
// `category` is equal to
// `transaction_csv`.
type ExportCreateParamsTransactionCsv struct {
	// Filter exported Transactions to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter results by time range on the `created_at` attribute.
	CreatedAt *ExportCreateParamsTransactionCsvCreatedAt `json:"created_at,omitempty"`
}

// ExportCreateParamsTransactionCsvCreatedAt filter results by time range on
// the `created_at` attribute.
type ExportCreateParamsTransactionCsvCreatedAt struct {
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

// ExportCreateParamsVendorCsv options for the created export. Required if
// `category` is equal to `vendor_csv`.
type ExportCreateParamsVendorCsv struct {
}

// ExportCreateParamsVoidedCheck options for the created export. Required if
// `category` is equal to
// `voided_check`.
type ExportCreateParamsVoidedCheck struct {
	// The Account Number for the voided check.
	AccountNumberID string `json:"account_number_id"`
	// The payer information to be printed on the check.
	Payer []ExportCreateParamsVoidedCheckPayer `json:"payer,omitempty"`
}

// ExportCreateParamsVoidedCheckPayer models an Increase API object.
type ExportCreateParamsVoidedCheckPayer struct {
	// The contents of the line.
	Line string `json:"line"`
}

// ExportListParams models an Increase API object.
type ExportListParams struct {
	// Filter Exports for those with the specified category.
	Category  *ExportListParamsCategory  `json:"category,omitempty"`
	CreatedAt *ExportListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor       *string                       `json:"cursor,omitempty"`
	Form1099Int  *ExportListParamsForm1099Int  `json:"form_1099_int,omitempty"`
	Form1099Misc *ExportListParamsForm1099Misc `json:"form_1099_misc,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit  *int64                  `json:"limit,omitempty"`
	Status *ExportListParamsStatus `json:"status,omitempty"`
}

// ExportListParamsCreatedAt models an Increase API object.
type ExportListParamsCreatedAt struct {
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

// ExportListParamsForm1099Int models an Increase API object.
type ExportListParamsForm1099Int struct {
	// Filter Form 1099-INT Exports to those for the specified Account.
	AccountID *string `json:"account_id,omitempty"`
}

// ExportListParamsForm1099Misc models an Increase API object.
type ExportListParamsForm1099Misc struct {
	// Filter Form 1099-MISC Exports to those for the specified Account.
	AccountID *string `json:"account_id,omitempty"`
}

// ExportListParamsStatus models an Increase API object.
type ExportListParamsStatus struct {
	// Filter Exports for those with the specified status or statuses. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []ExportListParamsStatusIn `json:"in,omitempty"`
}

// ExportCategory the category of the Export. We may add additional possible
// values for this enum
// over time; your application should be able to handle that gracefully.
type ExportCategory string

const (
	ExportCategoryAccountStatementOfx          ExportCategory = "account_statement_ofx"
	ExportCategoryAccountStatementBai2         ExportCategory = "account_statement_bai2"
	ExportCategoryTransactionCsv               ExportCategory = "transaction_csv"
	ExportCategoryBalanceCsv                   ExportCategory = "balance_csv"
	ExportCategoryBookkeepingAccountBalanceCsv ExportCategory = "bookkeeping_account_balance_csv"
	ExportCategoryEntityCsv                    ExportCategory = "entity_csv"
	ExportCategoryVendorCsv                    ExportCategory = "vendor_csv"
	ExportCategoryDashboardTableCsv            ExportCategory = "dashboard_table_csv"
	ExportCategoryAccountVerificationLetter    ExportCategory = "account_verification_letter"
	ExportCategoryFundingInstructions          ExportCategory = "funding_instructions"
	ExportCategoryForm1099Int                  ExportCategory = "form_1099_int"
	ExportCategoryForm1099Misc                 ExportCategory = "form_1099_misc"
	ExportCategoryFeeCsv                       ExportCategory = "fee_csv"
	ExportCategoryVoidedCheck                  ExportCategory = "voided_check"
	ExportCategoryDailyAccountBalanceCsv       ExportCategory = "daily_account_balance_csv"
)

// IsKnown reports whether ExportCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExportCategory) IsKnown() bool {
	switch r {
	case ExportCategoryAccountStatementOfx, ExportCategoryAccountStatementBai2, ExportCategoryTransactionCsv, ExportCategoryBalanceCsv, ExportCategoryBookkeepingAccountBalanceCsv, ExportCategoryEntityCsv, ExportCategoryVendorCsv, ExportCategoryDashboardTableCsv, ExportCategoryAccountVerificationLetter, ExportCategoryFundingInstructions, ExportCategoryForm1099Int, ExportCategoryForm1099Misc, ExportCategoryFeeCsv, ExportCategoryVoidedCheck, ExportCategoryDailyAccountBalanceCsv:
		return true
	}
	return false
}

// ExportStatus the status of the Export.
type ExportStatus string

const (
	ExportStatusPending  ExportStatus = "pending"
	ExportStatusComplete ExportStatus = "complete"
	ExportStatusFailed   ExportStatus = "failed"
)

// IsKnown reports whether ExportStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExportStatus) IsKnown() bool {
	switch r {
	case ExportStatusPending, ExportStatusComplete, ExportStatusFailed:
		return true
	}
	return false
}

// ExportType A constant representing the object's type. For this resource it
// will always be
// `export`.
type ExportType string

const (
	ExportTypeExport ExportType = "export"
)

// IsKnown reports whether ExportType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExportType) IsKnown() bool {
	return r == ExportTypeExport
}

// ExportCreateParamsCategory the type of Export to create.
type ExportCreateParamsCategory string

const (
	ExportCreateParamsCategoryAccountStatementOfx          ExportCreateParamsCategory = "account_statement_ofx"
	ExportCreateParamsCategoryAccountStatementBai2         ExportCreateParamsCategory = "account_statement_bai2"
	ExportCreateParamsCategoryTransactionCsv               ExportCreateParamsCategory = "transaction_csv"
	ExportCreateParamsCategoryBalanceCsv                   ExportCreateParamsCategory = "balance_csv"
	ExportCreateParamsCategoryBookkeepingAccountBalanceCsv ExportCreateParamsCategory = "bookkeeping_account_balance_csv"
	ExportCreateParamsCategoryEntityCsv                    ExportCreateParamsCategory = "entity_csv"
	ExportCreateParamsCategoryVendorCsv                    ExportCreateParamsCategory = "vendor_csv"
	ExportCreateParamsCategoryAccountVerificationLetter    ExportCreateParamsCategory = "account_verification_letter"
	ExportCreateParamsCategoryFundingInstructions          ExportCreateParamsCategory = "funding_instructions"
	ExportCreateParamsCategoryFeeCsv                       ExportCreateParamsCategory = "fee_csv"
	ExportCreateParamsCategoryVoidedCheck                  ExportCreateParamsCategory = "voided_check"
	ExportCreateParamsCategoryDailyAccountBalanceCsv       ExportCreateParamsCategory = "daily_account_balance_csv"
)

// IsKnown reports whether ExportCreateParamsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExportCreateParamsCategory) IsKnown() bool {
	switch r {
	case ExportCreateParamsCategoryAccountStatementOfx, ExportCreateParamsCategoryAccountStatementBai2, ExportCreateParamsCategoryTransactionCsv, ExportCreateParamsCategoryBalanceCsv, ExportCreateParamsCategoryBookkeepingAccountBalanceCsv, ExportCreateParamsCategoryEntityCsv, ExportCreateParamsCategoryVendorCsv, ExportCreateParamsCategoryAccountVerificationLetter, ExportCreateParamsCategoryFundingInstructions, ExportCreateParamsCategoryFeeCsv, ExportCreateParamsCategoryVoidedCheck, ExportCreateParamsCategoryDailyAccountBalanceCsv:
		return true
	}
	return false
}

// ExportListParamsCategory filter Exports for those with the specified
// category.
type ExportListParamsCategory string

const (
	ExportListParamsCategoryAccountStatementOfx          ExportListParamsCategory = "account_statement_ofx"
	ExportListParamsCategoryAccountStatementBai2         ExportListParamsCategory = "account_statement_bai2"
	ExportListParamsCategoryTransactionCsv               ExportListParamsCategory = "transaction_csv"
	ExportListParamsCategoryBalanceCsv                   ExportListParamsCategory = "balance_csv"
	ExportListParamsCategoryBookkeepingAccountBalanceCsv ExportListParamsCategory = "bookkeeping_account_balance_csv"
	ExportListParamsCategoryEntityCsv                    ExportListParamsCategory = "entity_csv"
	ExportListParamsCategoryVendorCsv                    ExportListParamsCategory = "vendor_csv"
	ExportListParamsCategoryDashboardTableCsv            ExportListParamsCategory = "dashboard_table_csv"
	ExportListParamsCategoryAccountVerificationLetter    ExportListParamsCategory = "account_verification_letter"
	ExportListParamsCategoryFundingInstructions          ExportListParamsCategory = "funding_instructions"
	ExportListParamsCategoryForm1099Int                  ExportListParamsCategory = "form_1099_int"
	ExportListParamsCategoryForm1099Misc                 ExportListParamsCategory = "form_1099_misc"
	ExportListParamsCategoryFeeCsv                       ExportListParamsCategory = "fee_csv"
	ExportListParamsCategoryVoidedCheck                  ExportListParamsCategory = "voided_check"
	ExportListParamsCategoryDailyAccountBalanceCsv       ExportListParamsCategory = "daily_account_balance_csv"
)

// IsKnown reports whether ExportListParamsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExportListParamsCategory) IsKnown() bool {
	switch r {
	case ExportListParamsCategoryAccountStatementOfx, ExportListParamsCategoryAccountStatementBai2, ExportListParamsCategoryTransactionCsv, ExportListParamsCategoryBalanceCsv, ExportListParamsCategoryBookkeepingAccountBalanceCsv, ExportListParamsCategoryEntityCsv, ExportListParamsCategoryVendorCsv, ExportListParamsCategoryDashboardTableCsv, ExportListParamsCategoryAccountVerificationLetter, ExportListParamsCategoryFundingInstructions, ExportListParamsCategoryForm1099Int, ExportListParamsCategoryForm1099Misc, ExportListParamsCategoryFeeCsv, ExportListParamsCategoryVoidedCheck, ExportListParamsCategoryDailyAccountBalanceCsv:
		return true
	}
	return false
}

// ExportListParamsStatusIn models an Increase API object.
type ExportListParamsStatusIn string

const (
	ExportListParamsStatusInPending  ExportListParamsStatusIn = "pending"
	ExportListParamsStatusInComplete ExportListParamsStatusIn = "complete"
	ExportListParamsStatusInFailed   ExportListParamsStatusIn = "failed"
)

// IsKnown reports whether ExportListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExportListParamsStatusIn) IsKnown() bool {
	switch r {
	case ExportListParamsStatusInPending, ExportListParamsStatusInComplete, ExportListParamsStatusInFailed:
		return true
	}
	return false
}
