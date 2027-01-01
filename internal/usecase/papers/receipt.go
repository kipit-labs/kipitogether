package papers

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// plain is a line as the patterns below are written: small letters without accents, which tills and readers often lose.
var plain = strings.NewReplacer("à", "a", "â", "a", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "ô", "o", "ù", "u", "û", "u", "ç", "c")

var (
	// due is the line of what was to pay, paidBy of how it was: cash may be more than the total.
	due      = words(`total|net a payer|a payer|montant|to pay|balance due|amount due|amount`)
	notDue   = words(`sous-total|sous total|subtotal|sub-total|sub total|ht|hors taxes?|tva|vat|taxe?|remise|discount|economies?|savings?|points|rendu|change|excl\pL*`)
	paidCard = words(`cb|carte|cartes|visa|mastercard|maestro|amex|card|contactless|sans contact|twint|debit|apple pay|google pay`)
	paidCash = words(`especes?|cash|rendu|a rendre|monnaie|change`)

	// signs are what receipts say, each counted once.
	signs = []*regexp.Regexp{
		due, paidCard, paidCash,
		words(`tva|vat|ttc|ht`),
		words(`caisse|caissi\pL*|till|cashier|ticket client|pompe|pump|couverts?|covers|table \d+|serve(?:r|ur|use)|articles?|art|items?|qte|qty|order #?\d+`),
		words(`merci|thanks?|thank you|au revoir|a bientot`),
		words(`recu|receipt|facture|invoice|siret|retain|a conserver|acquittee?|ticket de caisse`),
	}
	// tickets are what tickets and bookings say, and receipts don't.
	tickets = []*regexp.Regexp{
		words(`reservation|booking|booked|confirmation|e-?ticket|e-?billet|billet|billets|voucher`),
		words(`passag\pL*|passengers?|voyageurs?|travell?ers?|guests?|boarding|embarquement`),
		words(`seats?|siege|voiture|coach|gate|porte|quai|platform`),
		words(`nuits?|nights?|nuitees?|check-?in|check-?out|arrivee|arrival`),
		words(`admission|admit|doors|portes|entree \pL+|entry|valid for|valable|show this|presente\pL*|concert|visite guidee|guided`),
	}

	iso  = regexp.MustCompile(`\b(?:EUR|USD|GBP|CHF|JPY)\b`)
	bare = regexp.MustCompile(`(?:^|[^\d.,])(` + amount + `)(?:[^\d\pL.,%]|$)`)
	// misread is a 0 as readers see it on a worn receipt: 12,7@.
	misread = regexp.MustCompile(`(\d[.,]?)[@Oo]`)
	// notShop are first lines that aren't the name of who sold.
	notShop = words(`tel|ticket|recu|receipt|facture|invoice|date|table|caisse|order|siret|tva|vat|total|rue|avenue|street|road|lane|www|client|duplicata|copie|copy`)
	welcome = regexp.MustCompile(`(?i)^(?:bienvenue (?:chez|à|a|au)|welcome to)\s+`)
)

// Read is what text seems to be, receipt, ticket or "" for anything else, and what it says read as a ticket and as a
// receipt. The trip's dates and today count as they do for ReadTicket.
func Read(text, starts, ends string, today time.Time) (string, domain.Ticket, domain.Receipt) {
	t, r := ReadTicket(text, starts, ends, today), ReadReceipt(text, starts, ends, today)
	low := plain.Replace(strings.ToLower(text))
	count := func(all []*regexp.Regexp) int {
		n := 0
		for _, is := range all {
			if is.MatchString(low) {
				n++
			}
		}
		return n
	}
	ticket := count(tickets)
	if t.From != "" {
		ticket += 2
	}
	// A receipt is of something bought: with only days to come, it is a booking.
	toCome := t.Date > today.Format(time.DateOnly) && r.Date == ""
	if n := count(signs); r.Total > 0 && n >= 2 && n > ticket && !toCome {
		return "receipt", t, r
	}
	if t.Date != "" && (t.From != "" || t.Place != "" || t.Starts != "") || ticket >= 2 {
		return "ticket", t, r
	}
	return "", t, r
}

// ReadReceipt is what text, read in a receipt, seems to say.
func ReadReceipt(text, starts, ends string, today time.Time) domain.Receipt {
	p := pageOf(text)
	r := domain.Receipt{Shop: shopOf(p), Unsure: []string{}}
	now := today.Format(time.DateOnly)
	past := slices.DeleteFunc(datesOf(p, starts, ends, today), func(d date) bool { return d.day > now })
	if len(past) > 0 {
		at := max(slices.IndexFunc(past, func(d date) bool { return d.trip }), 0)
		r.Date = past[at].day
		if past[at].guess {
			r.Unsure = append(r.Unsure, "date")
		}
	}
	var sure bool
	if r.Total, r.Currency, sure = totalOf(p); r.Total > 0 && !sure {
		r.Unsure = append(r.Unsure, "total")
	}
	return r
}

// totalOf is what was paid, and whether the receipt says so: the most of its totals, else what the card paid, else the most
// of all its amounts.
func totalOf(p page) (int64, string, bool) {
	var totals, cards, all []int64
	currency := ""
	waits := false // for the total said on the line before
	for _, row := range p {
		var cells []string
		for _, c := range row {
			cells = append(cells, c.text)
		}
		line := misread.ReplaceAllString(strings.Join(cells, "  "), "${1}0")
		if m := price.FindStringSubmatch(line); m != nil && currency == "" {
			if currency = m[1] + m[4]; currencies[currency] != "" {
				currency = currencies[currency]
			}
		}
		n := lastAmount(line, currency)
		low := plain.Replace(strings.ToLower(line))
		isDue := due.MatchString(low) && !notDue.MatchString(strings.ReplaceAll(low, "ttc", ""))
		switch {
		case n == 0:
			waits = isDue
			continue
		case isDue, waits && !strings.ContainsFunc(line, unicode.IsLower):
			totals = append(totals, n)
		case paidCard.MatchString(low):
			cards = append(cards, n)
		case !paidCash.MatchString(low) && !notDue.MatchString(low):
			all = append(all, n)
		}
		waits = false
	}
	if currency == "" {
		for _, row := range p {
			for _, c := range row {
				if m := iso.FindString(c.text); m != "" && currency == "" {
					currency = m
				}
			}
		}
	}
	for i, found := range [][]int64{totals, cards, all} {
		if len(found) > 0 {
			return slices.Max(found), currency, i < 2
		}
	}
	return 0, currency, false
}

// lastAmount is the line's last amount with cents, or beside a currency: a quantity has neither.
func lastAmount(line, currency string) int64 {
	line = dmy.ReplaceAllString(line, " ")
	best, at := int64(0), -1
	for _, m := range price.FindAllStringSubmatchIndex(line, -1) {
		for _, g := range []int{2, 3} {
			if m[2*g] > at {
				at, best = m[2*g], minor(line[m[2*g]:m[2*g+1]], currency)
			}
		}
	}
	for _, m := range bare.FindAllStringSubmatchIndex(line, -1) {
		if s := line[m[2]:m[3]]; m[2] > at && cents.MatchString(s) {
			at, best = m[2], minor(s, currency)
		}
	}
	return best
}

// shopOf is the first line that reads as a name, of the first ones.
func shopOf(p page) string {
	for _, row := range p[:min(len(p), 6)] {
		s := name(welcome.ReplaceAllString(row[0].text, ""))
		letters, long := 0, 0
		for w := range strings.FieldsSeq(s) {
			n := 0
			for _, r := range w {
				if unicode.IsLetter(r) {
					n++
				}
			}
			letters, long = letters+n, max(long, n)
		}
		if s == "" || long < 3 || letters*3 < len([]rune(s))*2 || notShop.MatchString(plain.Replace(strings.ToLower(s))) {
			continue
		}
		return s
	}
	return ""
}
