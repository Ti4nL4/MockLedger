// Package accounting produces the Trial Balance and reserve views. For every asset_id
// over POSTED transactions it verifies sum(Debit) = sum(Credit) and
// Assets + Expenses = Liabilities + Equity + Revenue.
package accounting
