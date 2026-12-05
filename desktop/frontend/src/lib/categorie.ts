import {
  ArrowDownLeft, Briefcase, Car, Dumbbell, Gift, HeartPulse, House, PartyPopper, Plane, Receipt, Repeat,
  Scale, ShoppingBag, ShoppingCart, Tag, UtensilsCrossed, Zap,
} from '@lucide/svelte'
import type { Categoria } from './tipi'
import { ALTRO, SERIE } from './tema'

// Icona scelta dal nome della categoria (parole chiave); se nessuna corrisponde, un'etichetta.
const ICONE: [RegExp, typeof Tag][] = [
  [/casa|affitto|mutuo/i, House],
  [/bollett|utenz|luce|gas/i, Zap],
  [/^spesa|supermerc|aliment/i, ShoppingCart],
  [/cibo|ristor|bar|pranz|cena/i, UtensilsCrossed],
  [/viagg|volo/i, Plane],
  [/trasport|auto|benzin|treno/i, Car],
  [/uscit|svago|diverti/i, PartyPopper],
  [/sport|palestr/i, Dumbbell],
  [/abbonam/i, Repeat],
  [/regal/i, Gift],
  [/salute|farmac|medic/i, HeartPulse],
  [/shopping|vestit/i, ShoppingBag],
  [/stipend/i, Briefcase],
  [/bonific|rimbors/i, ArrowDownLeft],
  [/rettific|non registrat/i, Scale],
  [/tasse|imposte/i, Receipt],
]

export function iconaCategoria(nome: string) {
  return ICONE.find(([re]) => re.test(nome))?.[1] ?? Tag
}

/** Colore di ogni categoria di spesa mostrata nei grafici (ordine della configurazione). */
export function coloriCategorie(categorie: Categoria[]): Map<string, string> {
  const m = new Map<string, string>()
  categorie.filter((c) => c.tipo === 'Spesa' && !c.escludi_grafico)
    .forEach((c, i) => m.set(c.nome, SERIE[i] ?? ALTRO))
  return m
}

export const coloreCategoria = (colori: Map<string, string>, nome: string) => colori.get(nome) ?? ALTRO
