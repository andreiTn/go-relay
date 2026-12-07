package gotenberg

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strings"
	"time"
)

//go:embed invoice.html
var invoiceHTML string

var invoiceTpl = template.Must(template.New("invoice").Parse(invoiceHTML))

// Invoice is the data for one statement PDF page.
type Invoice struct {
	Brand       string
	AccountID   string
	AccountName string
	StatementID string
	WindowStart string
	WindowEnd   string
	Units       int
	RateCents   int
	TotalCents  int
	TotalMoney  string
}

// RenderInvoice builds the HTML page Gotenberg turns into a PDF.
func RenderInvoice(accountID, statementID string, windowStart, windowEnd time.Time, units, totalCents int) ([]byte, error) {
	data := Invoice{
		Brand:       "Relay",
		AccountID:   accountID,
		AccountName: displayAccount(accountID),
		StatementID: statementID,
		WindowStart: windowStart.UTC().Format("2 Jan 2006"),
		WindowEnd:   windowEnd.UTC().Format("2 Jan 2006"),
		Units:       units,
		RateCents:   5,
		TotalCents:  totalCents,
		TotalMoney:  formatMoney(totalCents),
	}

	var buf bytes.Buffer
	if err := invoiceTpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("invoice template: %w", err)
	}
	return buf.Bytes(), nil
}

func displayAccount(id string) string {
	parts := strings.Split(id, "-")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

func formatMoney(cents int) string {
	if cents < 0 {
		cents = -cents
		return fmt.Sprintf("-$%d.%02d", cents/100, cents%100)
	}
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}
