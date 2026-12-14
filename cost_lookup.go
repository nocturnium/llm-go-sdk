package llms

import (
	"sort"
	"strings"
	"sync"
)

// PriceMatch says how LookupPricing found a rate card, best match first.
// The zero value means nothing matched.
type PriceMatch int

const (
	// PriceMatchNone means no credible rate card was found.
	PriceMatchNone PriceMatch = iota
	// PriceMatchExact means DefaultPricing has the exact "provider:model" key.
	// It is the only match ModelTokenPricing and EstimateCost make.
	PriceMatchExact
	// PriceMatchNormalized means the model matched after normalization: lower
	// case, a vendor prefix dropped or mapped to its provider, separators
	// unified, and a trailing date, version or "-latest" suffix stripped. It is
	// the same model, so the rate is expected to be right.
	PriceMatchNormalized
	// PriceMatchEstimated means another provider that sells the same model has a
	// card. The highest rate among those providers is used, so an estimate errs
	// toward over-counting. Treat it as a guess.
	PriceMatchEstimated
)

// String returns the lower-case name of the match tier.
func (m PriceMatch) String() string {
	switch m {
	case PriceMatchExact:
		return "exact"
	case PriceMatchNormalized:
		return "normalized"
	case PriceMatchEstimated:
		return "estimated"
	default:
		return "none"
	}
}

// PriceLookup is a rate card together with how and where it was found.
type PriceLookup struct {
	// Pricing is a copy of the matched card. Free entries ({}) come back as a
	// zero Pricing with ok=true, which is a deliberate free price, not a miss.
	Pricing Pricing
	// Match is the tier that produced the card.
	Match PriceMatch
	// Key is the DefaultPricing key the card came from, such as
	// "togetherai:Qwen/Qwen3.8-Flash".
	Key string
}

// LookupPricing finds a best-effort rate card for a provider/model in
// DefaultPricing. It tries, in order, an exact key (PriceMatchExact), a
// normalized id (PriceMatchNormalized) and the same model sold by another
// provider (PriceMatchEstimated). The boolean is false when nothing credible
// matches, including an empty model and an ambiguous one; a miss is never a
// zero price.
//
// Unlike ModelTokenPricing, which stays exact-only, this can return a card for a
// model the table does not list under that provider. Apply a caller's own
// override first and use this only where none is known. See
// LookupPricingDetail for the matched key.
//
// The normalized index is built from DefaultPricing on first use, so edit the
// table before the first lookup. It is safe for concurrent use.
func LookupPricing(provider Provider, model string) (Pricing, PriceMatch, bool) {
	res, ok := LookupPricingDetail(provider, model)
	return res.Pricing, res.Match, ok
}

// LookupPricingDetail is LookupPricing with the matched DefaultPricing key.
func LookupPricingDetail(provider Provider, model string) (PriceLookup, bool) {
	if strings.TrimSpace(model) == "" {
		return PriceLookup{}, false
	}
	if card, ok := DefaultPricing[modelPricingKey(provider, model)]; ok {
		return PriceLookup{
			Pricing: clonePricing(card),
			Match:   PriceMatchExact,
			Key:     modelPricingKey(provider, model),
		}, true
	}
	return defaultPriceIndex().lookup(provider, model)
}

// EstimateCostBestEffort prices usage with LookupPricing, so it prices models
// EstimateCost leaves unknown. The PriceMatch tells the caller how far to trust
// the figure, and the boolean is false when no card was found.
//
// EstimateCost and ModelTokenPricing are unchanged and stay exact-only. A
// caller's own rates (a CostTracker with custom pricing, or an operator
// override) must be applied before this: call it only for models those rates do
// not cover, otherwise an estimate can shadow a price the caller set.
func EstimateCostBestEffort(provider Provider, model string, usage Usage) (float64, PriceMatch, bool) {
	res, ok := LookupPricingDetail(provider, model)
	if !ok {
		return 0, PriceMatchNone, false
	}
	return res.Pricing.cost(usage), res.Match, true
}

// providerForVendor maps an OpenRouter or Hugging Face style vendor prefix to
// the provider that sells that vendor's own models.
var providerForVendor = map[string]string{
	"openai":      string(ProviderOpenAI),
	"anthropic":   string(ProviderAnthropic),
	"google":      string(ProviderGemini),
	"deepseek":    string(ProviderDeepSeek),
	"deepseek-ai": string(ProviderDeepSeek),
	"mistralai":   string(ProviderMistral),
	"z-ai":        string(ProviderZAI),
	"zai-org":     string(ProviderZAI),
}

// normalizedModel is a model id reduced for matching.
type normalizedModel struct {
	id     string // lower case, vendor dropped, separators unified
	base   string // id with a trailing date or version suffix stripped
	alias  bool   // the id ends in "-latest", a moving alias with no fixed card
	vendor string // lower-case first path segment, or ""
}

// normalizeModel reduces a model id for matching. Case is folded, the text
// before the last "/" is dropped (and its first segment kept as the vendor),
// "_" and spaces become "-", and a "." between digits becomes "-" so
// "claude-fable-5.2" and "claude-fable-5-2" agree.
func normalizeModel(model string) normalizedModel {
	s := strings.ToLower(strings.TrimSpace(model))
	var n normalizedModel
	if i := strings.LastIndexByte(s, '/'); i >= 0 {
		n.vendor, _, _ = strings.Cut(s, "/")
		s = s[i+1:]
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '_' || c == ' ':
			c = '-'
		case c == '.' && i > 0 && i+1 < len(s) && isDigit(s[i-1]) && isDigit(s[i+1]):
			c = '-'
		}
		if c == '-' && b.Len() > 0 && s[i-1] == '-' {
			continue
		}
		b.WriteByte(c)
	}
	n.id = strings.Trim(b.String(), "-")
	n.base = stripVersionSuffix(n.id)
	n.alias = strings.HasSuffix(n.id, "-latest")
	return n
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// allDigits reports whether s is non-empty and all ASCII digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// atoi2 parses a two digit string already known to be digits.
func atoi2(s string) int { return int(s[0]-'0')*10 + int(s[1]-'0') }

// validMonthDay reports whether mm and dd (two digit strings) form a plausible
// calendar month and day.
func validMonthDay(mm, dd string) bool {
	m, d := atoi2(mm), atoi2(dd)
	return m >= 1 && m <= 12 && d >= 1 && d <= 31
}

// stripVersionSuffix removes one trailing release marker from a normalized id:
// "-latest", "-YYYY-MM-DD", "-YYYYMMDD", "-MM-DD", "-MMDD" or "-YYMM". It
// returns the id unchanged when none is present or nothing would be left.
func stripVersionSuffix(id string) string {
	if t, ok := strings.CutSuffix(id, "-latest"); ok && t != "" {
		return t
	}
	parts := strings.Split(id, "-")
	n := len(parts)
	cut := 0 // number of trailing hyphen separated parts to drop
	switch {
	case n >= 4 && len(parts[n-3]) == 4 && allDigits(parts[n-3]) &&
		(parts[n-3][:2] == "19" || parts[n-3][:2] == "20") &&
		len(parts[n-2]) == 2 && len(parts[n-1]) == 2 &&
		allDigits(parts[n-2]) && allDigits(parts[n-1]) && validMonthDay(parts[n-2], parts[n-1]):
		cut = 3
	case n >= 2 && len(parts[n-1]) == 8 && allDigits(parts[n-1]) &&
		(parts[n-1][:2] == "19" || parts[n-1][:2] == "20"):
		cut = 1
	case n >= 3 && len(parts[n-2]) == 2 && len(parts[n-1]) == 2 &&
		allDigits(parts[n-2]) && allDigits(parts[n-1]) && validMonthDay(parts[n-2], parts[n-1]) &&
		!allDigits(parts[n-3]):
		cut = 2
	case n >= 2 && len(parts[n-1]) == 4 && allDigits(parts[n-1]):
		d := parts[n-1]
		yymm := atoi2(d[:2]) >= 20 && atoi2(d[:2]) <= 29 && atoi2(d[2:]) >= 1 && atoi2(d[2:]) <= 12
		if yymm || validMonthDay(d[:2], d[2:]) {
			cut = 1
		}
	}
	if cut == 0 || cut >= n {
		return id
	}
	return strings.Join(parts[:n-cut], "-")
}

// priceEntry is one DefaultPricing card with its parsed key.
type priceEntry struct {
	key      string
	provider string
	card     Pricing
	n        normalizedModel
}

// rate orders cards by how much they cost, for choosing the highest.
func (e priceEntry) rate() float64 { return e.card.Input + e.card.Output }

// higherRate reports whether a should win over b: the higher combined rate,
// then the smaller key, so the choice never depends on map order.
func higherRate(a, b priceEntry) bool {
	if a.rate() != b.rate() {
		return a.rate() > b.rate()
	}
	return a.key < b.key
}

// priceIndex is an immutable lookup structure over a pricing table.
type priceIndex struct {
	// byProvider holds each provider's cards by normalized id. Colliding ids in
	// one provider keep the highest rate, so a free entry loses to a priced one.
	byProvider map[string]map[string]priceEntry
	// byID holds, per normalized id, the highest priced card over all providers.
	// Free cards are left out: an estimate must not turn into a zero price.
	byID map[string]priceEntry
	// idsByBase lists the distinct priced normalized ids that share a base id,
	// sorted.
	idsByBase map[string][]string
}

var (
	defaultIndexOnce sync.Once
	defaultIndex     *priceIndex
)

// defaultPriceIndex builds the index over DefaultPricing once.
func defaultPriceIndex() *priceIndex {
	defaultIndexOnce.Do(func() { defaultIndex = newPriceIndex(DefaultPricing) })
	return defaultIndex
}

// newPriceIndex indexes a "provider:model" pricing table.
func newPriceIndex(table map[string]Pricing) *priceIndex {
	ix := &priceIndex{
		byProvider: make(map[string]map[string]priceEntry),
		byID:       make(map[string]priceEntry),
		idsByBase:  make(map[string][]string),
	}
	for key, card := range table {
		prov, model, ok := strings.Cut(key, ":")
		if !ok {
			continue
		}
		e := priceEntry{key: key, provider: prov, card: clonePricing(card), n: normalizeModel(model)}
		if e.n.id == "" {
			continue
		}
		m := ix.byProvider[prov]
		if m == nil {
			m = make(map[string]priceEntry)
			ix.byProvider[prov] = m
		}
		if cur, seen := m[e.n.id]; !seen || higherRate(e, cur) {
			m[e.n.id] = e
		}
		if e.rate() > 0 {
			if cur, seen := ix.byID[e.n.id]; !seen || higherRate(e, cur) {
				ix.byID[e.n.id] = e
			}
		}
	}
	for id, e := range ix.byID {
		ix.idsByBase[e.n.base] = append(ix.idsByBase[e.n.base], id)
	}
	for _, ids := range ix.idsByBase {
		sort.Strings(ids)
	}
	return ix
}

// lookup runs the normalized and estimated tiers; the exact tier is the
// caller's.
func (ix *priceIndex) lookup(provider Provider, model string) (PriceLookup, bool) {
	n := normalizeModel(model)
	if n.id == "" {
		return PriceLookup{}, false
	}
	if e, ok := ix.normalized(string(provider), n); ok {
		return PriceLookup{Pricing: clonePricing(e.card), Match: PriceMatchNormalized, Key: e.key}, true
	}
	if e, ok := ix.estimated(n); ok {
		return PriceLookup{Pricing: clonePricing(e.card), Match: PriceMatchEstimated, Key: e.key}, true
	}
	return PriceLookup{}, false
}

// normalized looks in the caller's provider, then in the provider the vendor
// prefix names, trying the full id before the suffix-stripped one.
func (ix *priceIndex) normalized(provider string, n normalizedModel) (priceEntry, bool) {
	vendorProv := providerForVendor[n.vendor]
	for _, id := range [2]string{n.id, n.base} {
		for _, prov := range [2]string{provider, vendorProv} {
			if prov == "" {
				continue
			}
			if e, ok := ix.byProvider[prov][id]; ok {
				return e, true
			}
		}
		if n.base == n.id {
			break
		}
	}
	return priceEntry{}, false
}

// estimated takes the same model's card from any provider that sells it. A full
// id match wins. Otherwise the base id must belong to exactly one distinct
// model id, since two dated releases of one family may be priced differently.
// A "-latest" alias is never estimated from a pinned release, because the
// release it points at moves.
func (ix *priceIndex) estimated(n normalizedModel) (priceEntry, bool) {
	if e, ok := ix.byID[n.id]; ok {
		return e, true
	}
	if n.alias {
		return priceEntry{}, false
	}
	if ids := ix.idsByBase[n.base]; len(ids) == 1 {
		return ix.byID[ids[0]], true
	}
	return priceEntry{}, false
}
