import { useRef, useState } from 'react'
import { signOut } from '../api/auth'
import { fetchForecast, fetchJournal, sendOrder } from '../api/client'
import type { Forecast, KnownLore, KnownSystem, Seen, SeenPerson, Told } from '../api/contract'
import { keyOf } from '../api/crew'
import { useLive } from '../api/live'
import { materialOf } from '../api/lore'
import { planetOf, systemOf } from '../api/systems'
import { t } from '../i18n'
import { join, latest, shown } from './journal'
import { StockTable } from './Stock'
import { Tree } from './Technologies'

/** The world seen from outside the game: what happens, why, and the means to intervene (ADR 0012). */
export function Admin({ onRefused }: { onRefused: () => void }) {
  const [events, setEvents] = useState<Told[]>([])
  const [failed, setFailed] = useState(false)
  const [more, setMore] = useState(true)
  const [choices, setChoices] = useState(false)
  const wanted = useRef(choices) // an answer to the other choice comes too late
  const load = (before?: number) => {
    const asked = wanted.current
    return fetchJournal(asked, before).then(
      (read) => {
        if (asked !== wanted.current) return
        setFailed(false)
        if (before !== undefined) setMore(read.length > 0)
        setEvents((known) => join(known, read))
      },
      () => setFailed(true),
    )
  }
  const show = (all: boolean) => {
    wanted.current = all
    setChoices(all)
    setEvents([])
    setMore(true)
    void load()
  }
  const { seen, systems, crew, stock, lore, study, connected } = useLive({
    as: 'observer',
    onRefused,
    onWelcome: () => void load(), // also after a cut: the news missed are in the journal
    onNews: (news) => {
      const more = shown(news.events, wanted.current)
      if (more.length > 0) setEvents((known) => latest(join(known, more)))
    },
  })
  const oldest = events.at(-1)?.seq

  return (
    <main className="admin">
      <header>
        <h1>{t.admin.title}</h1>
        <p className="quiet">{t.admin.unseen}</p>
        <nav>
          <span role="status" className="quiet">{connected ? '' : seen ? t.lost : t.connecting}</span>
          <a href="/">{t.toGame}</a>
          <button type="button" onClick={() => { signOut(); location.assign('/') }}>{t.signOut}</button>
        </nav>
      </header>
      <div className="aside">
        {seen && <Now seen={seen} systems={systems} />}
        {seen && <section><h2>{t.entries.stock}</h2><StockTable stock={stock} lore={lore} /></section>}
        {seen && <Act seen={seen} />}
        <Sandbox />
      </div>
      <div className="aside">
        {lore && study && <section className="technologies"><h2>{t.entries.technologies}</h2><Tree lore={lore} study={study} /></section>}
        {crew.length > 0 && <Crew crew={crew} lore={lore} />}
        <section className="journal">
          <h2>{t.admin.journal}</h2>
          <label className="check"><input type="checkbox" checked={choices} onChange={(event) => show(event.target.checked)} />{t.admin.choices}</label>
          {failed && <p role="alert">{t.admin.journalFailed}</p>}
          <table>
            <thead>
              <tr><th>{t.admin.when}</th><th>{t.admin.what}</th><th>{t.admin.why}</th></tr>
            </thead>
            <tbody>
              {events.map((event) => (
                <tr key={event.seq} className={event.why === 'order' ? 'ordered' : undefined}>
                  <td className="figures">{t.time(event.time)}</td>
                  <td>{t.admin.told(event)}</td>
                  <td className="quiet">{t.admin.cause(event)}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {more && oldest !== undefined && oldest > 1 && <button type="button" onClick={() => void load(oldest)}>{t.admin.older}</button>}
        </section>
      </div>
    </main>
  )
}

function Now({ seen, systems }: { seen: Seen; systems: readonly KnownSystem[] }) {
  const system = systemOf(systems, seen.system)
  const [beside, next] = [seen.voyage?.planet, seen.course.next].map((planet) => planetOf(systems, seen.system, planet))
  return (
    <section>
      <h2>{t.admin.now}</h2>
      <dl>
        <dt>{t.admin.clock}</dt><dd className="figures">{t.time(seen.time)}</dd>
        <dt>{t.admin.tick}</dt><dd className="figures">{t.admin.tickValue(seen.tick)}</dd>
        <dt>{t.admin.players}</dt><dd>{t.admin.watched(seen.watched)}</dd>
        <dt>{t.admin.vigil}</dt><dd className={seen.vigil.guards ? 'figures guarded' : 'figures exposed'}>{t.vigil(seen.vigil)}</dd>
        <dt>{t.admin.system}</dt><dd>{system ? system.name : t.admin.between}</dd>
        {beside && seen.voyage && (
          <>
            <dt>{t.admin.voyage}</dt><dd className="figures">{t.voyage(beside.name, seen.voyage)}</dd>
            <dt>{t.admin.next}</dt><dd>{next ? next.name : t.admin.noNext}</dd>
          </>
        )}
        {seen.jump.to && <><dt>{t.admin.jump}</dt><dd className="figures">{t.jump(seen.jump, systemOf(systems, seen.jump.to)?.name)}</dd></>}
        <dt>{t.course.speed}</dt><dd>{t.course.speeds[seen.course.speed]}</dd>
        <dt>{t.admin.works}</dt><dd className="figures">{seen.works ? t.admin.worksLeft(seen.works) : t.admin.noWorks}</dd>
      </dl>
    </section>
  )
}

function Crew({ crew, lore }: { crew: readonly SeenPerson[]; lore: KnownLore | null }) {
  return (
    <section>
      <h2>{t.admin.crew}</h2>
      <div className="crew">
        <table>
          <thead>
            <tr><th>{t.admin.who}</th><th>{t.crew.doing}</th><th>{t.crew.where}</th><th>{t.crew.since}</th><th>{t.crew.hunger}</th><th>{t.crew.fatigue}</th><th>{t.crew.morale}</th></tr>
          </thead>
          <tbody>
            {crew.map((person) => (
              <tr key={keyOf(person.who)}>
                <td>{t.name(person.who)}</td>
                <td>{t.crew.activity(person, materialOf(lore, person.load)?.name ?? null)}</td>
                <td>{t.crew.place(person.place)}</td>
                <td className="quiet figures">{t.time(person.since)}</td>
                <td className="figures">{person.needs?.hunger}</td>
                <td className="figures">{person.needs?.fatigue}</td>
                <td className="figures">{person.needs?.morale}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}

function Act({ seen }: { seen: Seen }) {
  const [failed, setFailed] = useState(false)
  const { lifted } = seen.vigil
  return (
    <section>
      <h2>{t.admin.act}</h2>
      <p className="quiet">{lifted ? t.admin.restoreHelp : t.admin.liftHelp}</p>
      <button type="button" onClick={() => sendOrder(lifted ? 'restore_vigil' : 'lift_vigil').then(() => setFailed(false), () => setFailed(true))}>
        {lifted ? t.admin.restore : t.admin.lift}
      </button>
      {failed && <p role="alert">{t.admin.actFailed}</p>}
    </section>
  )
}

function Sandbox() {
  const [state, setState] = useState<Forecast | 'running' | 'failed' | null>(null)
  return (
    <section>
      <h2>{t.admin.sandbox}</h2>
      <p className="quiet">{t.admin.sandboxHelp}</p>
      <form
        onSubmit={(event) => {
          event.preventDefault()
          const days = Number(new FormData(event.currentTarget).get('days'))
          setState('running')
          fetchForecast(days).then(setState, () => setState('failed'))
        }}
      >
        <label>{t.admin.days}<input name="days" type="number" min={1} max={365} defaultValue={100} required /></label>
        <button type="submit" disabled={state === 'running'}>{state === 'running' ? t.admin.running : t.admin.run}</button>
      </form>
      {state === 'failed' && <p role="alert">{t.admin.forecastFailed}</p>}
      {state && typeof state === 'object' && (
        <div role="status">
          <p>{t.admin.forecast(state.days, state.ms)}</p>
          <dl>
            <dt>{t.admin.clock}</dt><dd className="figures">{t.time(state.seen.time)}</dd>
            {state.counts.map(({ kind, events }) => [<dt key={kind}>{t.admin.kind(kind)}</dt>, <dd key={`${kind} n`} className="figures">{t.admin.times(events)}</dd>])}
          </dl>
        </div>
      )}
    </section>
  )
}
