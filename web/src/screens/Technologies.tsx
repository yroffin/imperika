import { useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { DecisionRequest, KnownLore, SeenStudy } from '../api/contract'
import { namesOf } from '../api/lore'
import { t } from '../i18n'
import { Changes } from './Found'

type Choose = (kind: DecisionRequest['kind'], technology: string | null) => void

/** The technologies of the players: what is known, what is studied, and the goal of all. A choice shows once the server has it (ADR 0036). */
export function Technologies({ lore, study, onClose, onRefused }: { lore: KnownLore; study: SeenStudy; onClose: () => void; onRefused: () => void }) {
  const [failed, setFailed] = useState(false)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  const choose: Choose = (kind, technology) => {
    decide(kind, { technology })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  return (
    <section ref={panel} className="panel sheet technologies" tabIndex={-1} aria-label={t.technologies.title}>
      <header>
        <h2>{t.technologies.title}</h2>
        <button type="button" onClick={onClose}>{t.technologies.close}</button>
      </header>
      <Tree lore={lore} study={study} choose={choose} />
      <p role="alert">{failed && t.technologies.failed}</p>
    </section>
  )
}

/** The graph by columns, as the server places it, and what there is to read of the one picked. Without choose, one only reads. */
export function Tree({ lore: { technologies, materials }, study, choose }: { lore: KnownLore; study: SeenStudy; choose?: Choose }) {
  const [picked, setPicked] = useState(study.goal)
  /** What was picked by hand is brought in sight, not what is there when it opens. */
  const [byHand, setByHand] = useState(false)
  const name = (i: number) => technologies[i]?.about?.name ?? t.technologies.unknown
  const columns = Array.from({ length: Math.max(0, ...technologies.map(({ column }) => column + 1)) }, (_, column) => technologies.flatMap((one, i) => (one.column === column ? [i] : [])))
  const studied = study.studied === null ? undefined : study.progress[study.studied]
  return (
    <>
      <p>{study.goal === null ? t.technologies.noGoal : t.technologies.goal(name(study.goal))}</p>
      {study.studied !== null && studied && <p className="figures">{t.technologies.studied(name(study.studied), studied)}</p>}
      {study.misses && <p className="waits">{t.technologies.missing}</p>}
      {study.printers === 0 && <p className="waits">{t.technologies.noPrinter(choose !== undefined)}</p>}
      <div className="tree">
        {columns.map((column, i) => (
          <ul key={i}>
            {column.map((i) => (
              <li key={i}><Row name={name(i)} found={technologies[i]?.about != null} progress={study.progress[i]} goal={study.goal === i} picked={picked === i} onPick={() => { setPicked(i); setByHand(true) }} /></li>
            ))}
          </ul>
        ))}
      </div>
      {picked === null || !technologies[picked] ? <p className="quiet">{t.technologies.pick}</p> : <Detail key={picked} lore={{ technologies, materials }} study={study} of={picked} name={name} choose={choose} comes={byHand} />}
    </>
  )
}

/** One of the graph. Its standing is written, and shows by its mark and its edge too: not by its colour alone. */
function Row({ name, found, progress, goal, picked, onPick }: { name: string; found: boolean; progress: SeenStudy['progress'][number] | undefined; goal: boolean; picked: boolean; onPick: () => void }) {
  if (!progress) return null
  const { standing, made } = progress
  return (
    <button type="button" className={`technology ${standing}`} aria-pressed={picked} onClick={onPick}>
      <strong>{name}</strong>
      <span className="quiet">{found ? t.technologies.standing(standing) : t.technologies.toFind}</span>
      {standing !== 'known' && (made > 0 || standing === 'studied') && <span className="figures quiet">{t.technologies.trials(progress)}</span>}
      {goal && <span className="state">{t.technologies.isGoal}</span>}
    </button>
  )
}

function Detail({ lore, study, of, name, choose, comes }: { lore: Pick<KnownLore, 'technologies' | 'materials'>; study: SeenStudy; of: number; name: (of: number) => string; choose: Choose | undefined; comes: boolean }) {
  const detail = useRef<HTMLDivElement>(null)
  useEffect(() => { if (comes) detail.current?.scrollIntoView({ block: 'nearest' }) }, [])
  const [technology, progress] = [lore.technologies[of], study.progress[of]]
  if (!technology || !progress) return null
  const { about, needs } = technology
  return (
    <div ref={detail} className="detail">
      <h3>{name(of)}</h3>
      <p className="quiet">{about ? t.technologies.standing(progress.standing) : t.technologies.toFind}</p>
      {about && <p>{about.description}</p>}
      {about && about.changes.length > 0 && <><h4>{t.technologies.changes}</h4><Changes about={about} /></>}
      {about?.recipe && (
        <>
          <h4>{t.technologies.recipe}</h4>
          <p className="figures">{t.printer.makes(about.recipe, namesOf(lore, about.recipe.takes))}</p>
          <p>{about.recipe.description} {about.recipe.role}</p>
        </>
      )}
      {needs.length > 0 && (
        <>
          <h4>{t.technologies.needs}</h4>
          <ul className="needs">{needs.map((need) => <li key={need}>{t.technologies.need(name(need), lore.technologies[need]?.about ? study.progress[need]?.standing : undefined)}</li>)}</ul>
        </>
      )}
      {about && about.trials > 0 && progress.standing !== 'known' && (
        <>
          <h4>{t.technologies.trial}</h4>
          <p className="figures">{t.technologies.takes(namesOf(lore, about.takes), progress.left)}</p>
        </>
      )}
      {choose && about && (study.goal === of || study.open.includes(of)) && (
        <div className="actions">
          {study.goal === of
            ? <button type="button" onClick={() => choose('drop_goal', null)}>{t.technologies.drop}</button>
            : <button type="button" className="primary" onClick={() => choose('choose_goal', about.id)}>{t.technologies.aim}</button>}
        </div>
      )}
    </div>
  )
}
