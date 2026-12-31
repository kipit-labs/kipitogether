package papers

import (
	"regexp"
	"slices"
	"strings"
)

const (
	sign   = `€|EUR|\$|USD|£|GBP|CHF|¥|JPY`
	amount = `\d{1,3}(?:[ \x{a0}\x{202f}.,']\d{3})+(?:[.,]\d{2})?|\d+(?:[.,]\d{2})?`
)

var (
	price      = regexp.MustCompile(`(?:(` + sign + `)\s?(` + amount + `)|(` + amount + `)\s?(` + sign + `))(?:[^\d\pL]|$)`)
	currencies = map[string]string{"€": "EUR", "$": "USD", "£": "GBP", "¥": "JPY"}
	total      = words(`total|montant|amount|à payer|payé|paid|prix payé|to pay|ttc`)
	notTotal   = words(`sous-total|subtotal|sub-total|reste|acompte|deposit|balance|taxes?|fees?|frais|remise|discount|per|par`)
	cents      = regexp.MustCompile(`[.,](\d{2})$`)
)

// priceOf is what it costs in all, and whether it is a guess between several amounts.
func priceOf(p page) (int64, string, bool) {
	type found struct {
		n        int64
		currency string
	}
	var totals, all []found
	for _, row := range p {
		var line []string
		for _, c := range row {
			line = append(line, c.text)
		}
		text := strings.Join(line, "  ")
		for _, m := range price.FindAllStringSubmatch(text, -1) {
			f := found{currency: m[1] + m[4]}
			if c := currencies[f.currency]; c != "" {
				f.currency = c
			}
			s := m[2] + m[3]
			c := cents.FindString(s)
			for _, r := range s[:len(s)-len(c)] + strings.TrimLeft(c, ".,") {
				if r >= '0' && r <= '9' {
					f.n = f.n*10 + int64(r-'0')
				}
			}
			if c == "" && f.currency != "JPY" {
				f.n *= 100
			}
			if f.n == 0 || len(s) > 14 {
				continue
			}
			all = append(all, f)
			if total.MatchString(text) && !notTotal.MatchString(text) {
				totals = append(totals, f)
			}
		}
	}
	guess := len(totals) == 0
	if guess {
		totals = all
	}
	if len(totals) == 0 {
		return 0, "", false
	}
	best := slices.MaxFunc(totals, func(a, b found) int { return int(a.n - b.n) })
	guess = guess && slices.ContainsFunc(all, func(f found) bool { return f != best })
	return best.n, best.currency, guess
}
