/**
 * Validation de formulaire sans TDesign, pour les écrans passés à shadcn-vue.
 * Accepte les mêmes règles que `t-form` (required, min, max, email, pattern, validator),
 * ce qui permet de garder les règles partagées comme `newPasswordRules`.
 */
export interface FieldRule {
  type?: string
  required?: boolean
  min?: number | boolean
  max?: number | boolean
  email?: boolean | object
  pattern?: RegExp | string
  // Même forme que TDesign : booléen, ou { result, message }.
  validator?: (value: any, ...rest: any[]) => unknown
  message?: string
}

export type RuleSet = Record<string, FieldRule[]>

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

/** Premier message d'erreur du champ, ou chaîne vide si la valeur est valide. */
export async function validateField(value: unknown, rules: FieldRule[] = []): Promise<string> {
  const str = value == null ? '' : String(value)
  for (const rule of rules) {
    const msg = rule.message || ''
    if (rule.required && str.trim() === '') return msg
    // Comme TDesign : les autres règles ne s'appliquent pas à un champ vide facultatif.
    if (str === '' && !rule.validator) continue
    if (typeof rule.min === 'number' && str.length < rule.min) return msg
    if (typeof rule.max === 'number' && str.length > rule.max) return msg
    if (rule.email && !EMAIL_RE.test(str)) return msg
    if (rule.pattern && !new RegExp(rule.pattern).test(str)) return msg
    if (rule.validator) {
      const res = (await rule.validator(value)) as unknown
      if (res && typeof res === 'object' && 'result' in res) {
        if (!(res as { result: unknown }).result) return (res as { message?: string }).message || msg
      } else if (!res) return msg
    }
  }
  return ''
}

/** Valide tout le formulaire ; renvoie les erreurs par champ (vide si tout est valide). */
export async function validateForm(data: Record<string, unknown>, rules: RuleSet): Promise<Record<string, string>> {
  const errors: Record<string, string> = {}
  for (const [name, fieldRules] of Object.entries(rules)) {
    const err = await validateField(data[name], fieldRules)
    if (err) errors[name] = err
  }
  return errors
}
