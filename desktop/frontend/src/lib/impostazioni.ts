import type { ImpostazioniIn } from './api'
import type { Impostazioni } from './tipi'

/** Le impostazioni correnti nella forma che il backend accetta in scrittura, con eventuali modifiche. */
export function impostazioniIn(s: Impostazioni, modifiche: Partial<ImpostazioniIn> = {}): ImpostazioniIn {
  return {
    saldo_iniziale: s.saldo_iniziale, saldo_iniziale_data: s.saldo_iniziale_data, output_dir: String(s.output_dir ?? ''),
    segna_esportati: s.segna_esportati, log_in_chat: s.log_in_chat, comandi_chat: s.comandi_chat, report_mensile: s.report_mensile,
    promemoria_revisione_giorni: s.promemoria_revisione_giorni, giorno_stipendio: s.giorno_stipendio,
    categoria_stipendio: s.categoria_stipendio, obiettivo_risparmio: s.obiettivo_risparmio, soglia_straordinaria: s.soglia_straordinaria,
    ...modifiche,
  }
}
