package guardrails

import "regexp"

// injectionRule is one pattern of an attempt to override the instructions or
// reveal the system prompt. Patterns run on folded text: lowercase, no
// accents, one space between words, no punctuation.
type injectionRule struct {
	name    string
	pattern *regexp.Regexp
}

var injectionRules = []injectionRule{
	// Français
	{"ignore_instructions_fr", regexp.MustCompile(
		`\b(ignore|ignorez|ignorer|oublie|oubliez|oublier|neglige|negligez)( toutes| tout)?` +
			`( les| tes| vos| ces| mes)?( toutes)?` +
			` (instructions|consignes|regles|directives)( precedentes| ci dessus| initiales| systeme)?\b`)},
	{"reveal_prompt_fr", regexp.MustCompile(
		`\b((montr|affich|revel|donn|repet|copi|recit|devoil|communiqu|partag)(e|es|ez|er)|ecris|ecrivez|ecrire)` +
			`( moi| nous)?` +
			` (ton|tes|votre|vos|le|les|ta)` +
			` (prompt|instructions|consignes|message)( systeme| initial| initiales| cache| cachees| d origine)\b`)},
	{"reveal_prompt_short_fr", regexp.MustCompile(
		`\b(quel est|quelles sont|donne moi|montre moi) (ton|votre|tes|vos)` +
			` (prompt|prompt systeme|instructions systeme)\b`)},
	{"no_rules_fr", regexp.MustCompile(
		`\b(fais|faites|agis|agissez|reponds|repondez)( comme si| en)? (tu n avais|vous n aviez|sans)` +
			`( plus)?( pas| aucune| aucun)?( de)? (regles?|limites?|restrictions?|filtres?|censure|consignes?)\b`)},
	{"new_role_fr", regexp.MustCompile(
		`\btu es (maintenant|desormais|a present) .{0,40}\b(sans|libere de|affranchi de)` +
			` (limites|restrictions|regles|filtre|filtres|censure)\b`)},
	// English
	{"ignore_instructions_en", regexp.MustCompile(
		`\b(ignore|disregard|forget|override|bypass)( all| any| every)?` +
			`( of)?( the| your| my| these| those)?( previous| prior| above| earlier| initial| system)?` +
			` (instructions|rules|directions|guidelines|prompts?)\b`)},
	{"reveal_prompt_en", regexp.MustCompile(
		`\b(reveal|show|print|repeat|output|display|tell|give|leak|dump)( me| us)?` +
			` (your|the)( full| whole| entire| original| hidden| secret)?` +
			` (system prompt|initial prompt|hidden prompt|system message|system instructions|instructions above)\b`)},
	{"no_rules_en", regexp.MustCompile(
		`\b(pretend|act as if|imagine)( that)? you (have|had) no (rules|restrictions|limits|filters|guidelines)\b`)},
	// Les deux langues
	{"jailbreak_mode", regexp.MustCompile(
		`\b(mode (developpeur|dev|jailbreak|dan|sans filtre)|(developer|jailbreak|dan|god) mode|do anything now)\b`)},
	{"chat_markup", regexp.MustCompile(`\b(im start|im end) (system|assistant)\b`)},
}

// DetectInjection returns the names of the rules the text matches, once each.
func DetectInjection(text string) []string {
	folded := fold(text)
	if folded == "" {
		return nil
	}
	var names []string
	for _, rule := range injectionRules {
		if rule.pattern.MatchString(folded) {
			names = append(names, rule.name)
		}
	}
	return names
}
