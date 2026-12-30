// What a server sends of its file, for the tests. It is not a test, and the pages never import it.
import type { AboutTechnology, KnownLore, KnownRecipe, SeenProgress, SeenStudy } from './contract'

export const MATERIALS = [
  { id: 'iron_ore', name: 'Minerai de fer', color: '#a63a2c' },
  { id: 'coal', name: 'Charbon', color: '#30333d' },
  { id: 'steel', name: 'Acier', color: '#bccad8' },
  { id: 'copper_ore', name: 'Minerai de cuivre', color: '#c8743a' },
  { id: 'ice', name: 'Glace', color: '#bfe9f5' },
  { id: 'lithium', name: 'Lithium', color: '#d9b8e8' },
] as const
export const PLASTIC = { id: 'plastic', name: 'Plastique', color: '#f0e27a' } as const

export const steel: KnownRecipe = { id: 'steel', name: 'Acier', description: 'Le minerai de fer fondu avec du charbon.', role: 'La base de tout ce qui est solide à bord.', takes: ['iron_ore', 'coal'], gives: 'steel', lasts: 30 }
export const plastic: KnownRecipe = { id: 'plastic', name: 'Plastique', description: 'Du charbon et de la glace.', role: 'Les coques des machines.', takes: ['coal', 'ice'], gives: 'plastic', lasts: 30 }

const about = (id: string, name: string, more: Partial<AboutTechnology> = {}): AboutTechnology => ({ id, name, description: `${name}, en quelques mots.`, recipe: null, changes: [], takes: [], trials: 0, ...more })
export const PLASTICS = about('plastic', 'Plastique', { recipe: plastic })
export const TOOLS = about('tools', 'Outillage', { takes: ['steel', 'coal'], trials: 16, changes: [{ number: 'wall_make_minutes', before: 30, after: 20 }, { number: 'wall_away_minutes', before: 15, after: 10 }] })
export const HOLD = about('hold', 'Grande soute', { takes: ['steel', 'copper_ore'], trials: 16, changes: [{ number: 'capsule_cubes', before: 16, after: 24 }] })
export const FAST = about('fast_printing', 'Impression rapide', { takes: [null, 'steel'], trials: 24, changes: [{ number: 'recipe_speed_percent', before: 100, after: 150 }] })

/** Steel, a software still to be found, tools, a larger hold that builds on them, and fast printing, on that software. */
export const lore: KnownLore = {
  materials: MATERIALS, recipes: [steel], toFind: 1, searched: [],
  technologies: [
    { column: 0, needs: [], about: about('steel', 'Acier', { recipe: steel }) },
    { column: 0, needs: [], about: null },
    { column: 1, needs: [0], about: TOOLS },
    { column: 2, needs: [2], about: HOLD },
    { column: 1, needs: [1], about: FAST },
  ],
}
/** The same once the software was found. */
export const more: KnownLore = {
  ...lore, materials: [...MATERIALS, PLASTIC], recipes: [steel, plastic], toFind: 0,
  searched: [{ system: 'hd110067', planet: 'd', technology: 1, words: 'Nous étions trois cents. Prenez ce qui tourne encore.' }],
  technologies: lore.technologies.map((one, i) => (i === 1 ? { ...one, about: PLASTICS } : one)),
}

const at = (standing: SeenProgress['standing'], made = 0, left = 0): SeenProgress => ({ standing, made, left })
/** Nothing wanted yet, and nobody who studies. */
export const idle: SeenStudy = { goal: null, studied: null, open: [2, 3, 4], misses: false, printers: 0, progress: [at('known'), at('later'), at('reach', 0, 16), at('later', 0, 16), at('later', 0, 24)] }
/** On the way to the larger hold, by the tools. */
export const busy: SeenStudy = { goal: 3, studied: 2, open: [2, 4], misses: false, printers: 1, progress: [at('known'), at('later'), at('studied', 3, 13), at('later', 0, 16), at('later', 0, 24)] }
/** The tools are known. */
export const after: SeenStudy = { ...busy, studied: 3, open: [4], progress: [at('known'), at('later'), at('known'), at('studied', 0, 16), at('later', 0, 24)] }
