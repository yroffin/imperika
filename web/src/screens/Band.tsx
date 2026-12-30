import { useLayoutEffect, useRef, useState } from 'react'
import type { KnownLore, KnownPlanet, KnownSystem, Seen, SeenPerson, SeenStock } from '../api/contract'
import { materialOf } from '../api/lore'
import { planetOf, systemOf } from '../api/systems'
import { t } from '../i18n'
import { Icon } from './Icon'

/** Pixels of a material: its colour and what is around it, then each digit. The numbers are all as wide. */
const COLOUR = 35
const DIGIT = 10
/** Those of "+3". */
const MORE = 40

/** The one that always stays: all that is built aboard takes some. An id of the file never changes (ADR 0036). */
const KEPT = 'steel'

/** The materials for which there is room, in their order, and how many are left out: those with no cube go first, from the last, then the last of the list, but never the steel. */
export function fitting<Line extends Pick<SeenStock, 'material' | 'total'>>(stock: readonly Line[], room: number): { readonly shown: readonly Line[]; readonly left: number } {
  const wide = (lines: readonly Line[]) => lines.reduce((sum, { total }) => sum + COLOUR + DIGIT * String(total).length, 0)
  let shown = stock
  while (wide(shown) + (shown.length < stock.length ? MORE : 0) > room) {
    const empty = shown.findLastIndex(({ material, total }) => total === 0 && material !== KEPT)
    const out = empty < 0 ? shown.findLastIndex(({ material }) => material !== KEPT) : empty
    if (out < 0) break
    shown = shown.toSpliced(out, 1)
  }
  return { shown, left: stock.length - shown.length }
}

/** What one reads, at the top of the screen (ADR 0041): the hour and the Vigil, where the ark is, what it has. All of it comes from the server. */
export function Band({ seen, systems, stock, lore, crew, connected, small, course, menu, menuButton, onCourse, onStock, onMenu }: {
  seen: Seen | null
  systems: readonly KnownSystem[]
  stock: readonly SeenStock[]
  lore: KnownLore | null
  crew: readonly SeenPerson[]
  connected: boolean
  /** The stock has its panel: there is no room for it here. */
  small: boolean
  /** Whether these are open. */
  course: boolean
  menu: boolean
  menuButton: (button: HTMLButtonElement | null) => void
  onCourse: () => void
  onStock: () => void
  onMenu: () => void
}) {
  const humans = crew.filter(({ who }) => who.name).length
  return (
    <header className="band" data-over="edge" aria-label={t.band.name}>
      <div className="now">
        {seen && <span className="clock figures"><strong>{t.band.hour(seen.time)}</strong> <span>{t.band.day(seen.time)}</span></span>}
        {seen && connected && (
          <span className="states figures">
            <span className={seen.vigil.guards ? 'guarded' : 'exposed'}><Icon of="vigil" />{t.vigil(seen.vigil)}</span>
            {seen.works && <span>{t.works(seen.works)}</span>}
          </span>
        )}
      </div>
      {seen && connected ? <Voyage seen={seen} systems={systems} open={course} onOpen={onCourse} /> : <span />}
      <div className="have">
        {seen && !small && <Materials stock={stock} lore={lore} onOpen={onStock} />}
        {crew.length > 0 && (
          <span className="aboard figures">
            <span role="img" aria-label={t.band.humans(humans)} title={t.band.humans(humans)}><Icon of="humans" /><strong>{humans}</strong></span>
            <span role="img" aria-label={t.band.robots(crew.length - humans)} title={t.band.robots(crew.length - humans)}><Icon of="robots" /><strong>{crew.length - humans}</strong></span>
          </span>
        )}
        <button ref={menuButton} type="button" className="to-menu" aria-label={t.band.menu} title={t.band.menu} aria-expanded={menu} onClick={onMenu}><Icon of="menu" /></button>
      </div>
    </header>
  )
}

/** Where the ark is, or goes, and what comes next, with the colours of the planet. During a jump, those of the star. */
function Voyage({ seen: { voyage, system, jump, course }, systems, open, onOpen }: { seen: Seen; systems: readonly KnownSystem[]; open: boolean; onOpen: () => void }) {
  const [beside, next]: readonly (KnownPlanet | undefined)[] = [voyage?.planet, course.next].map((planet) => planetOf(systems, system, planet))
  const to = systemOf(systems, jump.to)
  const jumping = !voyage || !beside
  const when = jumping ? t.band.arrives(jump.wait)
    : voyage.left !== null ? t.band.arrives(voyage.left)
      : to ? t.band.jumpsIn(to.name, jump.wait)
        : course.departs !== null && t.band.departs(course.departs)
  if (jumping && !to) return <span />
  return (
    <button type="button" className="voyage figures" data-over="edge" aria-expanded={open} onClick={onOpen}>
      <span className="ball" style={{ background: jumping ? to?.color : beside.clouds.color }} />
      <span className="lines">
        <strong>{jumping ? t.band.jumps(to?.name ?? '') : t.band.where(beside.name, voyage)}</strong>
        <span className="when">{when}</span>
        {next && <span>{t.next(next.name)}</span>}
      </span>
    </button>
  )
}

/** What is aboard in all, as much of it as there is room for. It opens the stock. */
function Materials({ stock, lore, onOpen }: { stock: readonly SeenStock[]; lore: KnownLore | null; onOpen: () => void }) {
  const place = useRef<HTMLDivElement>(null)
  const [room, setRoom] = useState(Infinity)
  useLayoutEffect(() => {
    if (!place.current) return
    setRoom(place.current.clientWidth)
    const watch = new ResizeObserver(([entry]) => { if (entry) setRoom(entry.contentRect.width) })
    watch.observe(place.current)
    return () => watch.disconnect()
  }, [])
  const { shown, left } = fitting(stock, room)
  return (
    <div ref={place} className="materials figures" role="group" aria-label={t.entries.stock}>
      {shown.map(({ material, total }) => {
        const known = materialOf(lore, material)
        const name = t.material(known?.name ?? null)
        return (
          <button key={material} type="button" aria-label={t.band.material(known?.name ?? null, total)} onClick={onOpen}>
            <span className="swatch" style={{ background: known?.color }} /><strong>{t.band.cubes(total)}</strong>
            <span className="name" aria-hidden="true">{name}</span>
          </button>
        )
      })}
      {left > 0 && room >= MORE && <button type="button" aria-label={t.band.others(left)} title={t.band.others(left)} onClick={onOpen}><strong>{t.band.more(left)}</strong></button>}
    </div>
  )
}
