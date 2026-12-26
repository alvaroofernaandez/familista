package listas

import (
	"encoding/json"
	"html"
	"strings"
)

// product is what a page says of the thing it sells, besides its meta tags.
type product struct {
	name, image string
	price       declared
}

// declared is a price said one or more times. Two different prices are none:
// they may be of another size, another product or another seller.
type declared struct {
	cents int64
	clash bool
}

func (d *declared) add(cents int64) {
	if cents == 0 {
		return
	}
	d.clash = d.clash || (d.cents != 0 && d.cents != cents)
	d.cents = cents
}

func (d declared) value() int64 {
	if d.clash {
		return 0
	}
	return d.cents
}

// readLD adds what a JSON-LD script says of a product.
func (p *product) readLD(script string) {
	// Shops put raw line breaks inside strings, which JSON forbids.
	script = strings.Map(func(r rune) rune {
		if r < ' ' {
			return ' '
		}
		return r
	}, script)
	dec := json.NewDecoder(strings.NewReader(script))
	dec.UseNumber()
	var doc any
	if dec.Decode(&doc) == nil {
		p.readNodes(doc)
	}
}

// readNodes looks for products only where a page puts its own, never among the related ones.
func (p *product) readNodes(v any) {
	for _, n := range nodes(v) {
		if !isType(n, "Product") && !isType(n, "Book") {
			for _, key := range []string{"@graph", "mainEntity", "object"} {
				p.readNodes(field(n, key))
			}
			continue
		}
		if p.name == "" {
			p.name = html.UnescapeString(text(field(n, "name")))
		}
		if p.image == "" {
			p.image = imageOf(field(n, "image"))
		}
		p.readOffers(field(n, "offers"))
		for _, edition := range nodes(field(n, "workExample")) {
			p.readOffers(field(edition, "offers"))
		}
	}
}

func (p *product) readOffers(v any) {
	for _, o := range nodes(v) {
		currency := text(field(o, "priceCurrency"))
		amount := text(field(o, "price"))
		if low := text(field(o, "lowPrice")); amount == "" && low == text(field(o, "highPrice")) {
			amount = low
		}
		p.price.add(euroCents(amount, currency))
		if amount != "" {
			continue
		}
		for _, spec := range nodes(field(o, "priceSpecification")) {
			if field(spec, "valueAddedTaxIncluded") != false {
				p.price.add(euroCents(text(field(spec, "price")), text(field(spec, "priceCurrency"))))
			}
		}
	}
}

// nodes are the objects of a value that may be one or a list of them.
func nodes(v any) []map[string]any {
	switch v := v.(type) {
	case map[string]any:
		return []map[string]any{v}
	case []any:
		var out []map[string]any
		for _, x := range v {
			if m, ok := x.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}

// field reads a key whatever its capitals: bookshops write "Price".
func field(n map[string]any, key string) any {
	if v, ok := n[key]; ok {
		return v
	}
	for k, v := range n {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return nil
}

func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	}
	return ""
}

func isType(n map[string]any, name string) bool {
	switch t := field(n, "@type").(type) {
	case string:
		return t == name
	case []any:
		for _, x := range t {
			if x == name {
				return true
			}
		}
	}
	return false
}

func imageOf(v any) string {
	if list, ok := v.([]any); ok {
		if len(list) == 0 {
			return ""
		}
		v = list[0]
	}
	if n, ok := v.(map[string]any); ok {
		if v = field(n, "contentUrl"); v == nil {
			v = field(n, "url")
		}
	}
	return text(v)
}
