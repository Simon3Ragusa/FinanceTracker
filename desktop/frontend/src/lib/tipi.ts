// Forma dei dati che il backend (Go) passa all'interfaccia. È la stessa della fotografia
// prodotta da tests/snapshot.py: i due devono restare allineati.

export type Tipo = 'Spesa' | 'Guadagno'

export interface Movimento {
  rif: string
  data: string // ISO "YYYY-MM-DDTHH:MM"
  tipo: Tipo
  categoria: string
  importo: number // sempre positivo
  note: string
  fonte: string // Telegram | Costo fisso | Manuale | Rettifica | Banca
}

export interface Categoria {
  nome: string
  tipo: Tipo
  alias: string[]
  escludi_grafico: boolean
}

export interface VoceBudget {
  nome: string
  base: number
  riporto: number
  speso: number
  budget: number
  rimanente: number
  perc: number
  sforato: boolean
}

export interface Mese {
  anno: number
  mese: number
  nome: string
  spese: number
  guadagni: number
  confronto: { spese: number; guadagni: number; etichetta: string } | null
  budget: VoceBudget[]
  movimenti: Movimento[]
}

export type Punto = [string, number]

export interface Previsione {
  oggi: string
  inizio: string
  fine: string
  aggiornato_al: string
  giorno_stipendio: number
  giorno_auto: boolean
  saldo_oggi: number
  saldo_prima_stipendio: number | null
  obiettivo_risparmio: number
  target: number
  fissi_netto: number
  disponibile: number
  al_giorno: number
  al_giorno_limite: number
  spese_variabili: number
  spese_totali: number
  entrate: number
  media_giornaliera: number
  giorni_periodo: number
  giorni_rimanenti: number
  giorni_con_dati: number
  dati_indietro: number
  giorni_da_proiettare: number
  saldo_previsto: number
  risparmio_previsto: number | null
  margine: number
  giorno_in_rosso: string | null
  esito: 'ok' | 'stretto' | 'rosso'
  pochi_dati: boolean
  frase_esito: string
  fissi_futuri: Movimento[]
  straordinarie: Movimento[]
  serie: Punto[]
  proiezione: Punto[]
}

export interface Checkpoint {
  id: string
  data: string
  saldo_reale: number
  saldo_stimato: number
  saldo_validato: number
  rettifica: number
  rettifica_rif: string
  spese: number
  guadagni: number
  n_movimenti: number
  note: string
  creato_il: string
  scostamento: number | null
}

export interface CostoFisso {
  id: string
  descrizione: string
  categoria: string
  importo: number
  giorno: number
  dal: string
  al: string
  attivo: boolean
}

export interface Impostazioni {
  saldo_iniziale: number
  saldo_iniziale_data: string
  giorno_stipendio: number
  categoria_stipendio: string
  obiettivo_risparmio: number
  soglia_straordinaria: number
  segna_esportati: boolean
  log_in_chat: boolean
  comandi_chat: boolean
  report_mensile: boolean
  promemoria_revisione_giorni: number
  [k: string]: unknown
}

export interface Dati {
  oggi: string
  saldo_stimato_oggi: number
  impostazioni: Impostazioni
  categorie: Categoria[]
  costi_fissi: CostoFisso[]
  budget: { totale: number; categorie: Record<string, number>; riporta_avanzo: boolean; soglia_avviso: number }
  mesi: Record<string, Mese> // chiave "YYYY-MM"
  previsione: Previsione
  revisione: { inizio: string; checkpoint: Checkpoint[]; pendenti: Movimento[] }
}
