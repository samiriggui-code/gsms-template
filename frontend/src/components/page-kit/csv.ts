/** Export CSV : fonctions pures, sans dépendance à l'interface. */

/** Une cellule CSV : séparateur « ; » (tableurs français), guillemets doublés, formules neutralisées. */
export function csvCell(value: string): string {
  const safe = /^[=+\-@\t\r]/.test(value) ? `'${value}` : value
  return /[";\n\r]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

/** Fichier CSV (UTF-8 avec BOM pour les tableurs) à partir de lignes déjà mises en texte. */
export function toCsv(header: string[], rows: string[][]): string {
  return '﻿' + [header, ...rows].map((r) => r.map(csvCell).join(';')).join('\r\n')
}
