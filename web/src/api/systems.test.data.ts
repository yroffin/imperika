// What a server sends of the file of the systems, for the tests. It is not a test, and the pages never import it.
import { readFileSync } from 'node:fs'
import { parse } from 'yaml'
import type { Clouds, KnownSystem } from './contract'

interface Written {
  systems: { id: string; name: string; star: { parsecs: number; color: string }; sky: { sun: boolean }; planets: { id: string; name: string; radius: number; holds: string[]; clouds: Clouds }[] }[]
}

/** The copy of the first file that the tests of the server use too: the one of the game may change without them. */
export const SAMPLE = readFileSync(new URL('../../../internal/infrastructure/technologies/sample/systems.yaml', import.meta.url), 'utf8')

export const knownOf = (file: string): KnownSystem[] => (parse(file) as Written).systems.map(({ id, name, star, sky, planets }) => ({
  system: id, name, color: star.color, lightYears: Math.round(star.parsecs * 32.61564) / 10, sunSeen: sky.sun,
  planets: planets.map((planet, i) => ({ planet: planet.id, name: planet.name, rank: i + 1, size: planet.radius, holds: planet.holds, forgotten: planet.id === 'd', clouds: planet.clouds })),
}))

export const systems = knownOf(SAMPLE)

const clouds = (color: string): Clouds => ({ color, band: '#202122', bands: 2, waves: 0.1, start: 4 })
/** The same with a planet more in the first system, and a third one: only the file changes. */
export const wider: readonly KnownSystem[] = [
  ...systems.map((system, i) => (i === 0 ? { ...system, planets: [...system.planets, { planet: 'far_one', name: 'Lointaine', rank: 7, size: 1.5, holds: ['ice'], forgotten: false, clouds: clouds('#101112') }] } : system)),
  { system: 'tertia', name: 'Tertia', color: '#ffeedd', lightYears: 65.2, sunSeen: true, planets: ['b', 'c'].map((planet, i) => ({ planet, name: `Tertia ${planet}`, rank: i + 1, size: 2, holds: ['coal'], forgotten: false, clouds: clouds(`#3${i}3333`) })) },
]
