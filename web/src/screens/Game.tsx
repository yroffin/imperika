import { type Ref, useEffect, useRef, useState } from 'react'
import type { Me, SeenPerson } from '../api/contract'
import { keyOf, suitOf } from '../api/crew'
import { useLive } from '../api/live'
import { t } from '../i18n'
import { View } from '../render/view'

export function Game({ me, version, onRefused }: { me: Me; version: string; onRefused: () => void }) {
  const live = useLive({ as: 'player', onRefused })
  const canvas = useRef<HTMLCanvasElement>(null)
  const portrait = useRef<HTMLDivElement>(null)
  const [chosen, setChosen] = useState<string | null>(null)
  const last = useRef({ live, chosen })
  useEffect(() => { last.current = { live, chosen } })
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => { if (event.key === 'Escape') setChosen(null) }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [])
  const [broken, setBroken] = useState(false)
  const [crewShown, setCrewShown] = useState(true)

  const { deck, seen, connected } = live
  useEffect(() => {
    if (!deck || !canvas.current) return
    let view: View
    try {
      view = new View(canvas.current, deck, setChosen, setCrewShown)
    } catch (error) {
      console.error(error)
      setBroken(true)
      return
    }
    let before = performance.now()
    let request = requestAnimationFrame(function image(now) {
      const { live: { seen, sky, crew, connected }, chosen } = last.current
      if (seen && sky) view.show(seen, sky, crew, chosen, portrait.current, connected, Math.max(0, now - before) / 1000)
      before = now
      request = requestAnimationFrame(image)
    })
    return () => {
      cancelAnimationFrame(request)
      view.dispose()
    }
  }, [deck === null]) // the plan of the ship does not change yet: a new welcome must not build the view again

  const person = live.crew.find(({ who }) => keyOf(who) === chosen)
  return (
    <>
      <canvas ref={canvas} className="view" />
      <div className="hud">
        <div className="panel">
          <h1>{t.title}</h1>
          <span className="quiet">{t.version(version)}</span>
          {me.admin && <a href="/admin">{t.toAdmin}</a>}
        </div>
        <div className="panel">
          {seen && <span className="figures">{t.time(seen.time)}</span>}
          {seen && connected && <span className={seen.vigil.guards ? 'figures guarded' : 'figures exposed'}>{t.vigil(seen.vigil)}</span>}
          {seen && connected && <span className="figures">{t.voyage(seen.voyage)}</span>}
          <span role="status" className="quiet">{connected ? (crewShown ? '' : t.crewLate) : seen ? t.lost : t.connecting}</span>
        </div>
        {person && <Person person={person} suit={suitOf(live.crew, person.who)} portrait={portrait} />}
        {broken ? <p className="panel message">{t.noWebGL}</p> : <p className="quiet help">{t.help}</p>}
      </div>
    </>
  )
}

/** The portrait is a window on the canvas behind: the 3D view draws in it, and listens to it. */
function Person({ person, suit, portrait }: { person: SeenPerson; suit: number | null; portrait: Ref<HTMLDivElement> }) {
  return (
    <section className="panel person">
      <div ref={portrait} className="portrait" tabIndex={0} role="img" aria-label={t.crew.portrait(person.who)} title={t.crew.turn} />
      <h2>{suit !== null && <span className="suit" style={{ background: `var(--color-suit-${suit})` }} />}{t.name(person.who)}</h2>
      <p className="quiet">{t.crew.kind(person.who)}</p>
      <dl>
        <dt>{t.crew.doing}</dt><dd>{t.crew.activity(person.doing)}</dd>
        <dt>{t.crew.where}</dt><dd>{t.crew.place(person.place)}</dd>
        {person.doing === 'walks' && <><dt>{t.crew.towards}</dt><dd>{t.crew.place(person.room)}</dd></>}
        <dt>{t.crew.since}</dt><dd className="figures">{t.time(person.since)}</dd>
        {person.needs && (
          <>
            <dt>{t.crew.hunger}</dt><dd className="figures">{t.crew.points(person.needs.hunger)}</dd>
            <dt>{t.crew.fatigue}</dt><dd className="figures">{t.crew.points(person.needs.fatigue)}</dd>
            <dt>{t.crew.morale}</dt><dd className="figures">{t.crew.points(person.needs.morale)}</dd>
          </>
        )}
      </dl>
    </section>
  )
}
