package guardrails

import (
	"math/big"
	"regexp"
	"strings"
)

// Kinds of personal data, as recorded in a finding.
const (
	PersonalEmail        = "email"
	PersonalPhone        = "phone"
	PersonalIBAN         = "iban"
	PersonalSocialNumber = "social_security_number"
	PersonalCard         = "card_number"
)

// What replaces each kind in a masked text.
var personalMasks = map[string]string{
	PersonalEmail:        "[e-mail masqué]",
	PersonalPhone:        "[téléphone masqué]",
	PersonalIBAN:         "[IBAN masqué]",
	PersonalSocialNumber: "[n° de sécurité sociale masqué]",
	PersonalCard:         "[carte bancaire masquée]",
}

// personalRule finds one kind of personal data. valid, when set, rejects a
// match that only looks like it (a number whose check digits are wrong).
type personalRule struct {
	kind    string
	pattern *regexp.Regexp
	valid   func(match string) bool
}

// Rules run in this order: an IBAN or a card number holds digit runs the
// phone rule would otherwise take.
var personalRules = []personalRule{
	{PersonalEmail, regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`), nil},
	{PersonalIBAN, regexp.MustCompile(`(?i)\b[A-Z]{2}\d{2}(?:[ ]?[A-Z0-9]){11,30}\b`), validIBAN},
	{PersonalSocialNumber, regexp.MustCompile(
		`\b[12][ .]?\d{2}[ .]?\d{2}[ .]?(?:\d{2}|2[ABab])[ .]?\d{3}[ .]?\d{3}[ .]?\d{2}\b`), validSocialNumber},
	{PersonalCard, regexp.MustCompile(`\b\d(?:[ \-]?\d){12,18}\b`), validCard},
	{PersonalPhone, regexp.MustCompile(
		`(?:\+33[ .\-]?|0033[ .\-]?|\b0)[1-9](?:[ .\-]?\d{2}){4}\b`), nil},
	{PersonalPhone, regexp.MustCompile(`\+[1-9]\d{0,2}(?:[ .\-]?\d{2,4}){3,5}\b`), nil},
}

// MaskPersonalData replaces the personal data found in text and returns the
// kinds found, once each, in the order of the rules.
func MaskPersonalData(text string) (string, []string) {
	var kinds []string
	seen := map[string]bool{}
	for _, rule := range personalRules {
		text = rule.pattern.ReplaceAllStringFunc(text, func(match string) string {
			if rule.valid != nil && !rule.valid(match) {
				return match
			}
			if !seen[rule.kind] {
				seen[rule.kind] = true
				kinds = append(kinds, rule.kind)
			}
			return personalMasks[rule.kind]
		})
	}
	return text, kinds
}

func compact(s string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == '.' {
			return -1
		}
		return r
	}, s)
}

// validIBAN checks the ISO 13616 checksum: the number rearranged, letters
// as 10–35, is 1 modulo 97.
func validIBAN(match string) bool {
	iban := strings.ToUpper(compact(match))
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	var digits strings.Builder
	for _, r := range rearranged {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			digits.WriteString(big.NewInt(int64(r-'A') + 10).String())
		default:
			return false
		}
	}
	n, ok := new(big.Int).SetString(digits.String(), 10)
	if !ok {
		return false
	}
	return new(big.Int).Mod(n, big.NewInt(97)).Int64() == 1
}

// validSocialNumber checks the key of a French NIR: 97 minus the first 13
// digits modulo 97, Corsica's 2A and 2B read as 19 and 18.
func validSocialNumber(match string) bool {
	nir := strings.ToUpper(compact(match))
	if len(nir) != 15 {
		return false
	}
	body, key := nir[:13], nir[13:]
	switch body[5:7] {
	case "2A":
		body = body[:5] + "19" + body[7:]
	case "2B":
		body = body[:5] + "18" + body[7:]
	}
	n, ok := new(big.Int).SetString(body, 10)
	if !ok {
		return false
	}
	k, ok := new(big.Int).SetString(key, 10)
	if !ok {
		return false
	}
	expected := 97 - new(big.Int).Mod(n, big.NewInt(97)).Int64()
	return k.Int64() == expected
}

// validCard checks the Luhn checksum of a 13 to 19 digit number.
func validCard(match string) bool {
	digits := compact(match)
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}
	sum := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}
