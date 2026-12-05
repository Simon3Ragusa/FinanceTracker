export const ESITO = {
  ok: { testo: 'In linea con l’obiettivo', cls: 'bg-pos-soft text-pos', colore: 'pos' },
  stretto: { testo: 'Sotto l’obiettivo', cls: 'bg-warn-soft text-warn', colore: 'warn' },
  rosso: { testo: 'Verso il rosso', cls: 'bg-neg-soft text-neg', colore: 'neg' },
} as const
