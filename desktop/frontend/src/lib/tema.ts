// Colori per i grafici (ECharts non legge le variabili CSS): stessi valori di app.css.

export interface Tema {
  scuro: boolean
  surface: string
  fg: string
  fg2: string
  muted: string
  line: string
  lineStrong: string
  accent: string
  pos: string
  neg: string
  warn: string
}

export const CHIARO: Tema = {
  scuro: false, surface: '#ffffff', fg: '#1b1a17', fg2: '#55534c', muted: '#8a877e', line: '#ebe9e4',
  lineStrong: '#d6d3cb', accent: '#2f6fd6', pos: '#1f9d55', neg: '#d93b3b', warn: '#c98500',
}

export const SCURO: Tema = {
  scuro: true, surface: '#1a1a19', fg: '#f0efec', fg2: '#c3c2b7', muted: '#8b897f', line: '#2a2a28',
  lineStrong: '#3a3a37', accent: '#4b8fe8', pos: '#3cc45f', neg: '#f06b6a', warn: '#f1b324',
}

// Palette categoriale (7 colori, ordine fisso, verificata per daltonismo): le categorie oltre la
// settima finiscono in "Altro".
export const SERIE = ['#3987E5', '#D95926', '#199E70', '#C98500', '#D55181', '#0CA30C', '#9085E9']
export const ALTRO = '#8a877e'
