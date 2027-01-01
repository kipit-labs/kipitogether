package papers

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// The text of a ticket is lines of cells: what a PDF lays out in columns has three spaces or more between two. A label
// ("From", "Départ") has its value after it, in the next cell, or under it.

type cell struct {
	text     string
	from, to int // columns
}

type page [][]cell

var gap = regexp.MustCompile(`\s{3,}`)

func pageOf(text string) page {
	var p page
	for line := range strings.Lines(strings.ReplaceAll(text, "\f", "\n")) {
		line = strings.TrimRight(line, " \r\n\t")
		var row []cell
		at := 0
		add := func(end int) {
			s := line[at:end]
			t := strings.TrimLeft(s, " \t")
			if t == "" {
				return
			}
			from := utf8.RuneCountInString(line[:end-len(t)])
			row = append(row, cell{t, from, from + utf8.RuneCountInString(t)})
		}
		for _, g := range gap.FindAllStringIndex(line, -1) {
			add(g[0])
			at = g[1]
		}
		if add(len(line)); len(row) > 0 {
			p = append(p, row)
		}
	}
	return p
}

// words is a pattern for any of the words w (a regexp each), whole.
func words(w string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|[^\pL])(?:` + w + `)(?:$|[^\pL])`)
}

var kinds = []struct {
	name string
	is   *regexp.Regexp
}{
	{"flight", words(`vols?|flights?|boarding|embarquement|airlines?|airways|air|airport|aéroport|gate|avion`)},
	{"train", words(`trains?|rails?|railway|tgv|ter|sncf|eurostar|voiture|platform|quai n°`)},
	{"bus", words(`bus|autobus|autocars?|cars|coaches|gare routière|ligne`)},
	{"ferry", words(`ferry|ferries|sailing|traversée|bateau|boat|cabin|cabine`)},
	{"stay", words(`h[oô]tel|refuge|g[iî]te|hostel|auberge|camping|campsite|chalet|hut|nights?|nuits?|nuitées?|check-?out|couchages?|rooms?|chambr\pL+|séjour`)},
}

func kindOf(text string) string {
	best, most := "", 0
	for _, k := range kinds {
		n := len(k.is.FindAllString(text, -1))
		if k.name == "stay" && n == 1 {
			continue // one word may be where to meet: "Beach Hut 4"
		}
		if n > most {
			best, most = k.name, n
		}
	}
	return best
}

func isJourney(kind string) bool { return kind != "" && kind != "stay" }

// aside is what a line says of the ticket's own story: when it was bought, until when it is changed.
var aside = words(`émis|edité|édité|imprimé|issued?|printed|booked on|ordered|order placed|order date|placed|purchased?|achat|achetée?|commandée?|` +
	`(?:réservation|booking) (?:faite|made)|réservé le|paid|payée? le|annul\pL*|cancel\pL*|échangeable|remboursable|refund\pL*|valid until|valable|né le|born|birth|naissance`)

// ReadTicket is what text, read in a ticket or a booking, seems to say. A date in the trip, from starts to ends ("" without
// dates), counts before any other; today tells the year of one that has none.
func ReadTicket(text, starts, ends string, today time.Time) domain.Ticket {
	p := pageOf(text)
	t := domain.Ticket{Kind: kindOf(text), Unsure: []string{}}
	unsure := func(field string, is bool) {
		if is {
			t.Unsure = append(t.Unsure, field)
		}
	}
	if isJourney(t.Kind) {
		t.From, t.To = wayOf(p)
	}
	if t.From == "" {
		if t.Place = placeOf(p); t.Place != "" && isJourney(t.Kind) {
			t.Kind = "" // a museum of trains
		}
	}
	var is bool
	t.Date, is = dateOf(p, starts, ends, today)
	unsure("date", is)
	t.Starts, t.Ends, is = timesOf(p, t.Kind)
	unsure("starts", is)
	t.Price, t.Currency, is = priceOf(p)
	unsure("price", is)
	return t
}

const months = `jan(?:uary|v(?:ier|\.)?|\.)?|f[eé]v(?:rier|r?\.?)?|feb(?:ruary|\.)?|mar(?:ch|s|\.)?|a[vp]r(?:il|\.)?|mai|may|juin|june?|juil(?:let|\.)?|july?|ao[uû]t|aug(?:ust|\.)?|` +
	`sep(?:t(?:ember|embre|\.)?|\.)?|oct(?:ober|obre|\.)?|nov(?:ember|embre|\.)?|d[eé]c(?:ember|embre|\.)?`

var (
	ymd      = regexp.MustCompile(`\b(20\d\d)-(\d\d)-(\d\d)\b`)
	dmy      = regexp.MustCompile(`\b(\d{1,2})[/.-](\d{1,2})[/.-](20\d\d|\d\d)\b`)
	dayMonth = regexp.MustCompile(`(?i)\b(\d{1,2})(?:er|st|nd|rd|th)?\s+(` + months + `)(?:[^\pL]|$),?\s*(20\d\d)?`)
	monthDay = regexp.MustCompile(`(?i)(?:^|[^\pL])(` + months + `)\s+(\d{1,2})(?:st|nd|rd|th)?\b(?:,?\s+(20\d\d))?`)
	// monthOf finds a month by its first letters, accents gone.
	monthOf = map[string]time.Month{"jan": 1, "fev": 2, "feb": 2, "mar": 3, "avr": 4, "apr": 4, "mai": 5, "may": 5, "juin": 6, "jun": 6, "juil": 7,
		"jul": 7, "aou": 8, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12}
	noAccent = strings.NewReplacer("é", "e", "É", "e", "û", "u", "Û", "u")
)

func month(name string) time.Month {
	name = strings.ToLower(noAccent.Replace(name))
	for _, n := range []int{4, 3} {
		if len(name) >= n {
			if m := monthOf[name[:n]]; m != 0 {
				return m
			}
		}
	}
	return 0
}

func number(s string) int { n, _ := strconv.Atoi(s); return n }

// day is that day, "" for none there is.
func day(y int, m time.Month, d int) string {
	at := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	if at.Day() != d || at.Month() != m {
		return ""
	}
	return at.Format(time.DateOnly)
}

type date struct {
	day string
	// aside is one of the ticket's own story, trip one in the trip.
	aside, trip, guess bool
}

// datesOf are the days p has, in its order.
func datesOf(p page, starts, ends string, today time.Time) []date {
	inTrip := func(d string) bool { return d != "" && starts != "" && d >= starts && d <= ends }
	var all []date
	for _, row := range p {
		for i, c := range row {
			by := aside.MatchString(c.text) || i > 0 && len(row) == 2 && aside.MatchString(row[0].text)
			add := func(d string, guess bool) {
				if d != "" {
					all = append(all, date{d, by, inTrip(d), guess})
				}
			}
			for _, m := range ymd.FindAllStringSubmatch(c.text, -1) {
				add(day(number(m[1]), time.Month(number(m[2])), number(m[3])), false)
			}
			for _, m := range dmy.FindAllStringSubmatch(c.text, -1) {
				a, b, y := number(m[1]), number(m[2]), number(m[3])
				if y < 100 {
					y += 2000
				}
				d, us := day(y, time.Month(b), a), day(y, time.Month(a), b)
				if d == "" || !inTrip(d) && inTrip(us) {
					d, us = us, d
				}
				add(d, us != "" && us != d && !inTrip(d))
			}
			for _, m := range dayMonth.FindAllStringSubmatch(c.text, -1) {
				add(withYear(m[3], month(m[2]), number(m[1]), inTrip, starts, today))
			}
			for _, m := range monthDay.FindAllStringSubmatch(c.text, -1) {
				if !dayMonth.MatchString(m[0]) {
					add(withYear(m[3], month(m[1]), number(m[2]), inTrip, starts, today))
				}
			}
		}
	}
	return all
}

// dateOf is the ticket's day, and whether it is a guess: the first of the trip's, else the first to come, else the first.
func dateOf(p page, starts, ends string, today time.Time) (string, bool) {
	all := datesOf(p, starts, ends, today)
	now := today.Format(time.DateOnly)
	for _, good := range []func(date) bool{
		func(d date) bool { return !d.aside && d.trip },
		func(d date) bool { return !d.aside && d.day >= now },
		func(d date) bool { return !d.aside },
	} {
		if i := slices.IndexFunc(all, good); i >= 0 {
			return all[i].day, all[i].guess
		}
	}
	if len(all) > 0 {
		return all[0].day, true
	}
	return "", false
}

func dated(s string) bool {
	return ymd.MatchString(s) || dmy.MatchString(s) || dayMonth.MatchString(s) || monthDay.MatchString(s)
}

// withYear is the day d of m in the year written, else in the trip's or the next to come; and whether that is a guess.
func withYear(year string, m time.Month, d int, inTrip func(string) bool, starts string, today time.Time) (string, bool) {
	if year != "" {
		return day(number(year), m, d), false
	}
	if at, err := time.Parse(time.DateOnly, starts); err == nil {
		for _, y := range []int{at.Year(), at.Year() + 1} {
			if s := day(y, m, d); inTrip(s) {
				return s, false
			}
		}
	}
	s := day(today.Year(), m, d)
	if s < today.Format(time.DateOnly) {
		s = day(today.Year()+1, m, d)
	}
	return s, true
}

var (
	clock = regexp.MustCompile(`(?i)\b(\d{1,2})\s?(?:[:h]\s?([0-5]\d)\b(?:\s?([ap])\.?m\b)?|([ap])\.?m\b|h(?:[^\pL\d]|$))`)
	// notWhen are the times that aren't the ticket's own: a gate closing, the hut's dinner, how long it takes.
	notWhen = words(`portes?|doors?|gate|bag|bagages?|clos\pL*|ferm\pL*|open\pL*|ouv\pL*|last entry|dernière|check-?out|until|till|jusqu\pL*|before|avant|` +
		`embarquement|boarding|early|dîner|diner|dinner|petit-déjeuner|breakfast|durée|duration|souper|limite|from \d+ minutes`)
	begins = words(`départs?|depart\pL*|dep|leaves?|sailing|check-?in|à partir|from|dès|starts?|begins?|show|début|entry|entrée|créneau|when|quand|heures?|horaires?|time|séance`)
	finish = words(`arriv\pL*|arr|ends?|fin`)
	doors  = words(`portes|doors`)
	joined = regexp.MustCompile(`(?i)^\s*(?:-|–|—|à|to|until|→)\s*$`)
)

type role int

const (
	none role = iota
	start
	end
	other
)

func roleOf(near, kind string) role {
	switch {
	case notWhen.MatchString(near) || aside.MatchString(near):
		return other
	case kind == "stay": // one arrives there first, and leaves another day
		if words(`départs?|departure`).MatchString(near) {
			return other
		}
		if finish.MatchString(near) || begins.MatchString(near) {
			return start
		}
	case begins.MatchString(near):
		return start
	case finish.MatchString(near):
		return end
	}
	return none
}

// timesOf are when it starts and ends, and whether the start is a guess between several.
func timesOf(p page, kind string) (starts, ends string, unsure bool) {
	type found struct {
		at   string
		role role
		door bool
	}
	var all []found
	for y, row := range p {
		for x, c := range row {
			from := 0
			for _, m := range clock.FindAllStringSubmatchIndex(c.text, -1) {
				at := timeAt(c.text, m)
				if at == "" {
					continue
				}
				before := c.text[from:m[0]]
				if i := strings.LastIndex(before, ". "); i >= 0 {
					before = before[i+1:]
				}
				from = m[1]
				if n := len(all); n > 0 && joined.MatchString(before) && all[n-1].role != other { // 09:30 - 12:30
					all = append(all, found{at, end, false})
					continue
				}
				r := roleOf(before, kind)
				if r == none && x > 0 {
					r = roleOf(row[x-1].text, kind)
				}
				for up := 1; r == none && up <= 3 && up <= y; up++ {
					for _, h := range p[y-up] {
						if h.from < c.to && c.from < h.to && !clock.MatchString(h.text) && !dated(h.text) {
							r = roleOf(h.text, kind)
						}
					}
				}
				all = append(all, found{at, r, doors.MatchString(before)})
			}
		}
	}
	first := func(is func(found) bool) string {
		if i := slices.IndexFunc(all, is); i >= 0 {
			return all[i].at
		}
		return ""
	}
	plain := slices.DeleteFunc(slices.Clone(all), func(f found) bool { return f.role != none })
	starts, ends = first(func(f found) bool { return f.role == start }), first(func(f found) bool { return f.role == end })
	if starts == "" && len(plain) > 0 {
		starts = plain[0].at
		if isJourney(kind) && ends == "" && len(plain) > 1 {
			ends = plain[1].at
		}
		unsure = !isJourney(kind) && len(plain) > 1
	}
	if starts == "" {
		starts = first(func(f found) bool { return f.door })
	}
	if kind == "stay" || starts == "" || ends == starts {
		ends = ""
	}
	return starts, ends, unsure
}

// timeAt is the time clock matched in s at m, "" when it is none.
func timeAt(s string, m []int) string {
	part := func(i int) string {
		if m[2*i] < 0 {
			return ""
		}
		return s[m[2*i]:m[2*i+1]]
	}
	h, half := number(part(1)), strings.ToLower(part(3)+part(4))
	if half != "" {
		if h < 1 || h > 12 {
			return ""
		}
		if h %= 12; half == "p" {
			h += 12
		}
	}
	if h > 23 {
		return ""
	}
	return time.Date(0, 1, 1, h, number(part(2)), 0, 0, time.UTC).Format("15:04")
}

var (
	arrow = regexp.MustCompile(`\s+(?:→|➔|➜|-{1,2}>|=>|>|»|—>|–>|_\.?|~)\s+`)
	dash  = regexp.MustCompile(`\s+[-–—]\s+`)
	// fromIs and toIs are labels: the surest first.
	fromIs = []*regexp.Regexp{label(`from|de|origin|origine|départ de|departing from`), label(`départ|departs?|departure|leaves`)}
	toIs   = []*regexp.Regexp{label(`to|à|a|vers|destination|arrivée à|arriving at`), label(`arrivée|arrives?|arrival`)}
	venue  = label(`lieu|venue|where|où|salle|location|meeting point|rendez-vous`)
	street = label(`adresse|address`)
	named  = regexp.MustCompile(`(?i)^(?:(?:le |la |the )?(?:h[oô]tel|refuge|g[iî]te|auberge|camping|chalet|mus[eé]e|museum|ch[aâ]teau|th[eé][aâ]tre)\s|.*\s(?:hotel|hostel|hut|museum|theatre|castle|campsite)$)`)
	// isLabel is a cell that says what others are, not one's value.
	isLabel = label(`date|time|heure|train|vol|flight|seats?|places?|class|classe|voiture|coach|from|to|de|à|départ|arrivée|departs?|departure|arrives?|arrival|total|prix|price`)
	code    = regexp.MustCompile(`\s*\([A-Z]{3}\)`)
)

func label(w string) *regexp.Regexp { return regexp.MustCompile(`(?i)^(?:` + w + `)(?:\s*:\s*|\s+|$)`) }

// name is s as a place's name, without the time or the code beside it; "" when it isn't one.
func name(s string) string {
	s = clock.ReplaceAllString(code.ReplaceAllString(s, ""), " ")
	s = strings.Trim(strings.Join(strings.Fields(s), " "), " ,;:-–")
	r, _ := utf8.DecodeRuneInString(s)
	if n := utf8.RuneCountInString(s); n < 2 || n > 80 || !unicode.IsUpper(r) && !unicode.IsDigit(r) || dated(s) {
		return ""
	}
	return s
}

// after is what the label is says, "" when nothing has it.
func (p page) after(is *regexp.Regexp) string {
	for y, row := range p {
		for x, c := range row {
			l := is.FindString(c.text)
			if l == "" {
				continue
			}
			if v := name(c.text[len(l):]); v != "" {
				return v
			}
			if strings.TrimSpace(clock.ReplaceAllString(c.text[len(l):], "")) != "" {
				continue // a sentence
			}
			if x+1 < len(row) && !isLabel.MatchString(row[x+1].text) {
				if v := name(row[x+1].text); v != "" {
					return v
				}
			}
			for down := 1; down <= 3 && y+down < len(p); down++ {
				for _, u := range p[y+down] {
					if u.from >= c.to || c.from >= u.to && u.from != c.from || isLabel.MatchString(u.text) {
						continue
					}
					if v := name(u.text); v != "" {
						return v
					}
				}
			}
		}
	}
	return ""
}

// wayOf is where a journey goes from and to, both or neither.
func wayOf(p page) (from, to string) {
	for i := range fromIs {
		if from, to = p.after(fromIs[i]), p.after(toIs[i]); from != "" && to != "" {
			return from, to
		}
	}
	for _, by := range []*regexp.Regexp{arrow, dash} {
		for _, row := range p {
			for _, c := range row {
				if s := by.Split(c.text, -1); len(s) == 2 && !strings.ContainsAny(c.text, "0123456789€$£") {
					if from, to = name(s[0]), name(s[1]); from != "" && to != "" {
						return from, to
					}
				}
			}
		}
	}
	// A time then a stop, line by line.
	var stops []string
	for _, row := range p {
		line := row[0].text
		if len(row) > 1 {
			line += " " + row[1].text
		}
		if at := clock.FindStringIndex(line); at != nil && at[0] == 0 {
			if v := name(line[at[1]:]); v != "" {
				stops = append(stops, v)
			}
		}
	}
	if len(stops) >= 2 {
		return stops[0], stops[len(stops)-1]
	}
	return "", ""
}

func placeOf(p page) string {
	if v := p.after(venue); v != "" {
		return v
	}
	for _, row := range p {
		for _, c := range row {
			if named.MatchString(c.text) {
				if v := name(c.text); v != "" {
					return v
				}
			}
		}
	}
	return p.after(street)
}
