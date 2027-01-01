package document

import (
	"fmt"
	"strings"

	"lockinspace/booking-service/internal/models"
)

// Receipt membuat E-Receipt satu booking lunas.
func Receipt(r models.Receipt, lang string) ([]byte, error) {
	p := newPage("P", lang, *r.InvoiceNumber)
	p.AddPage()
	p.header(p.t("receipt"), *r.InvoiceNumber)

	label, value := style{9, false, muted}, style{11, true, ink}
	y := 46.0
	field := func(offset float64, name, text string, width float64) {
		p.start(offset, y, name, label)
		p.start(offset, y+6, p.fit(text, value, width), value)
	}
	half := (p.width - 2*p.margin) / 2
	cancelled := r.Status == models.StatusCancelled
	status := p.t(statusLabel(cancelled, r.CancelPenaltyAmount))
	ref := "-"
	if r.PaymentRefID != nil {
		ref = *r.PaymentRefID
	}
	field(p.margin, p.t("customer"), r.CustomerName, half-6)
	field(p.margin+half, p.t("status"), status, half)
	y += 16
	field(p.margin, p.t("paidAt"), dateTime(*r.PaidAt, r.Timezone), half-6)
	field(p.margin+half, p.t("paymentRef"), ref, half)
	if company := r.Billing.CompanyName; company != "" {
		y += 16
		field(p.margin, p.t("billedTo"), company, half-6)
		if r.Billing.TaxID != "" {
			field(p.margin+half, p.t("taxID"), r.Billing.TaxID, half)
		}
		if r.Billing.Address != "" {
			y += 16
			field(p.margin, p.t("billingAddress"), strings.Join(strings.Fields(r.Billing.Address), " "), 2*half)
		}
	}
	y += 16
	p.rule(y - 5)
	y += 4
	field(p.margin, p.t("space"), r.SpaceTitle, 2*half)
	y += 16
	field(p.margin, p.t("starts"), dateTime(r.StartTime, r.Timezone), half-6)
	field(p.margin+half, p.t("ends"), dateTime(r.EndTime, r.Timezone), half)
	y += 16
	field(p.margin, p.t("duration"), fmt.Sprintf(p.t("hours"), r.DurationHours), half-6)
	if c := r.HostContact; c != nil {
		if c.Phone != "" {
			field(p.margin+half, p.t("hostPhone"), c.Phone, half)
		}
		if c.Email != "" {
			y += 16
			field(p.margin, p.t("hostEmail"), c.Email, 2*half)
		}
	}
	if r.AccessNote != "" {
		y += 16
		field(p.margin, p.t("accessNote"), strings.Join(strings.Fields(r.AccessNote), " "), 2*half)
	}
	y += 18

	row := style{10.5, false, ink}
	rows := [][2]string{{p.t("subtotal"), p.money(r.SubtotalAmount, r.Currency)}}
	for _, a := range r.Addons {
		rows = append(rows, [2]string{fmt.Sprintf("%s × %d", a.Name, a.Quantity), p.money(a.Amount, r.Currency)})
	}
	if r.DiscountAmount > 0 {
		name := p.t("discount")
		if r.VoucherCode != nil {
			name += " (" + *r.VoucherCode + ")"
		} else {
			name = p.t("lastMinute")
		}
		rows = append(rows, [2]string{name, "-" + p.money(r.DiscountAmount, r.Currency)})
	}
	if r.CardFeeAmount > 0 {
		rows = append(rows, [2]string{p.t("cardFee"), p.money(r.CardFeeAmount, r.Currency)})
	}
	rows = append(rows, [2]string{p.t("adminFee"), p.money(r.AdminFeeAmount, r.Currency)})
	if r.TaxAmount > 0 {
		rows = append(rows, [2]string{fmt.Sprintf("%s %s", p.taxName(r.Currency), p.percent(r.TaxRate)), p.money(r.TaxAmount, r.Currency)})
	}
	p.fill(p.margin, y-4, p.width-2*p.margin, float64(len(rows))*8+20, soft)
	inner := p.margin + 6
	y += 4
	for _, x := range rows {
		p.start(inner, y, x[0], row)
		p.end(inner, y, x[1], row)
		y += 8
	}
	total := style{14, true, brand}
	p.rule(y - 3)
	p.start(inner, y+5, p.t("total"), total)
	p.end(inner, y+5, p.money(r.TotalPaidAmount, r.Currency), total)
	if cancelled {
		y += 22
		if r.CancelPenaltyAmount > 0 {
			p.start(inner, y, p.t("penaltyOwner"), row)
			p.end(inner, y, p.money(r.CancelPenaltyAmount, r.Currency), row)
			y += 8
		}
		p.start(inner, y, p.t("refunded"), row)
		p.end(inner, y, p.money(r.RefundAmount, r.Currency), row)
	}

	for i, note := range strings.Split(p.t("receiptNote"), "\n") {
		p.start(p.margin, p.height-22+float64(i)*5, note, label)
	}
	return p.output(*r.PaidAt)
}
