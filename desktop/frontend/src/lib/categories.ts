import {
  ArrowDownLeft, Briefcase, Car, Dumbbell, Gift, HeartPulse, House, PartyPopper, Plane, Receipt, Repeat,
  Scale, ShoppingBag, ShoppingCart, Tag, UtensilsCrossed, Zap,
} from '@lucide/svelte'
import { EXPENSE, type Category } from './types'
import { OTHER, SERIES } from './theme'

// Icon chosen from the name of the category (keywords in Italian and English); a tag if none matches.
const ICONS: [RegExp, typeof Tag][] = [
  [/casa|affitto|mutuo|home|rent|mortgage/i, House],
  [/bollett|utenz|luce|gas|bill|utilit/i, Zap],
  [/^spesa|supermerc|aliment|grocer|supermarket/i, ShoppingCart],
  [/cibo|ristor|bar|pranz|cena|eating|restaurant|food|lunch|dinner/i, UtensilsCrossed],
  [/viagg|volo|travel|flight|trip/i, Plane],
  [/trasport|auto|benzin|treno|transport|car|fuel|train/i, Car],
  [/uscit|svago|diverti|going out|leisure|fun/i, PartyPopper],
  [/sport|palestr|gym/i, Dumbbell],
  [/abbonam|subscription/i, Repeat],
  [/regal|gift/i, Gift],
  [/salute|farmac|medic|health|pharmac|doctor/i, HeartPulse],
  [/shopping|vestit|cloth/i, ShoppingBag],
  [/stipend|salary|wage/i, Briefcase],
  [/bonific|rimbors|transfer|refund/i, ArrowDownLeft],
  [/rettific|non registrat|adjustment|unrecorded/i, Scale],
  [/tasse|imposte|tax/i, Receipt],
]

export function categoryIcon(name: string) {
  return ICONS.find(([re]) => re.test(name))?.[1] ?? Tag
}

/** Colour of every expense category shown in the charts (order of the configuration). */
export function categoryColors(categories: Category[]): Map<string, string> {
  const m = new Map<string, string>()
  categories.filter((c) => c.type === EXPENSE && !c.exclude_from_chart)
    .forEach((c, i) => m.set(c.name, SERIES[i] ?? OTHER))
  return m
}

export const categoryColor = (colors: Map<string, string>, name: string) => colors.get(name) ?? OTHER
