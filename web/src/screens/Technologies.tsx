import { type Ref, useEffect, useRef, useState } from 'react'
import { decide, isRefused } from '../api/client'
import type { DecisionRequest, KnownLore, SeenStudy } from '../api/contract'
import { namesOf } from '../api/lore'
import { t } from '../i18n'
import { Close } from './Close'
import { Changes } from './Found'
import { Gauge } from './Gauge'

type Choose = (kind: DecisionRequest['kind'], technology: string | null) => void

/** Chooses the goal of all, or takes it back, and tells whether the order failed. */
function useChoice(onRefused: () => void): readonly [Choose, boolean] {
  const [failed, setFailed] = useState(false)
  const choose: Choose = (kind, technology) => {
    decide(kind, { technology })
      .then(() => setFailed(false), (error: unknown) => (isRefused(error) ? onRefused() : setFailed(true)))
  }
  return [choose, failed]
}

/** The technologies of the players: what is known, what is studied, and the goal of all. A choice shows once the server has it (ADR 0036). */
export function Technologies({ lore, study, onClose, onRefused }: { lore: KnownLore; study: SeenStudy; onClose: () => void; onRefused: () => void }) {
  const [choose, failed] = useChoice(onRefused)
  const panel = useRef<HTMLElement>(null)
  useEffect(() => { panel.current?.focus() }, [])
  return (
    <section ref={panel} className="panel tray technologies" data-over="" tabIndex={-1} aria-label={t.entries.technologies}>
      <header>
        <h2>{t.entries.technologies}</h2>
        <Close onClose={onClose} />
      </header>
      <Tree lore={lore} study={study} choose={choose} />
      <p role="alert">{failed && t.technologies.failed}</p>
    </section>
  )
}

/** What is told at the right of the tree, of the one chosen: the same as in the list (ADR 0037). */
export function Chosen({ lore, study, of, side, onRefused }: { lore: KnownLore; study: SeenStudy; of: number; side: Ref<HTMLElement>; onRefused: () => void }) {
  const [choose, failed] = useChoice(onRefused)
  return (
    <section ref={side} className="panel sheet technologies side" data-over="" aria-label={nameOf(lore, of)}>
      <Detail key={of} lore={lore} study={study} of={of} choose={choose} comes={false} />
      <p role="alert">{failed && t.technologies.failed}</p>
    </section>
  )
}

const nameOf = ({ technologies }: Pick<KnownLore, 'technologies'>, i: number) => technologies[i]?.about?.name ?? t.technologies.unknown

/** What is wanted and what it changes, what is studied for it, and why it waits: at the left of the tree. */
export function Goal({ lore, study, side, chosen, help, onList, onClose }: { lore: KnownLore; study: SeenStudy; side: Ref<HTMLElement>; /** Whether another panel tells of one: a narrow window has no room for both and the tree. */ chosen: boolean; help: string; onList: () => void; onClose: () => void }) {
  const about = study.goal === null ? null : lore.technologies[study.goal]?.about
  const studied = study.studied === null ? undefined : study.progress[study.studied]
  return (
    <section ref={side} className={chosen ? 'panel goal yields' : 'panel goal'} data-over="" aria-label={t.entries.technologies}>
      <header>
        <h2>{t.entries.technologies}</h2>
        <Close onClose={onClose} />
      </header>
      {study.goal === null ? <p>{t.technologies.noGoal}</p> : (
        <div>
          <p className="quiet">{t.technologies.isGoal}</p>
          <strong>{nameOf(lore, study.goal)}</strong>
          {about && <Changes about={about} />}
        </div>
      )}
      {study.studied !== null && studied && (
        <div>
          <p className="quiet">{t.technologies.tree.studying}</p>
          <p className="figures"><strong>{nameOf(lore, study.studied)}</strong>{t.technologies.tree.made(studied)}</p>
          <Gauge of={(100 * studied.made) / Math.max(1, studied.made + studied.left)} tells="studied" />
        </div>
      )}
      <Waits study={study} chooses />
      <button type="button" onClick={onList}>{study.goal === null ? t.technologies.tree.aim : t.technologies.tree.change}</button>
      <p className="quiet help">{help}</p>
    </section>
  )
}

/** Why what is wanted waits. */
function Waits({ study, chooses }: { study: SeenStudy; chooses: boolean }) {
  return (
    <>
      {study.misses && <p className="waits">{t.technologies.missing}</p>}
      {study.printers === 0 && <p className="waits">{t.technologies.noPrinter(chooses)}</p>}
    </>
  )
}

/** The same in three lines, over the list. */
function Aims({ lore, study, chooses }: { lore: Pick<KnownLore, 'technologies'>; study: SeenStudy; chooses: boolean }) {
  const studied = study.studied === null ? undefined : study.progress[study.studied]
  return (
    <>
      <p>{study.goal === null ? t.technologies.noGoal : t.technologies.goal(nameOf(lore, study.goal))}</p>
      {study.studied !== null && studied && <p className="figures">{t.technologies.studied(nameOf(lore, study.studied), studied)}</p>}
      <Waits study={study} chooses={chooses} />
    </>
  )
}

/** The graph by columns, as the server places it, and what there is to read of the one picked. Without choose, one only reads. */
export function Tree({ lore: { technologies, materials }, study, choose }: { lore: KnownLore; study: SeenStudy; choose?: Choose }) {
  const [picked, setPicked] = useState(study.goal)
  /** What was picked by hand is brought in sight, not what is there when it opens. */
  const [byHand, setByHand] = useState(false)
  const columns = Array.from({ length: Math.max(0, ...technologies.map(({ column }) => column + 1)) }, (_, column) => technologies.flatMap((one, i) => (one.column === column ? [i] : [])))
  return (
    <>
      <Aims lore={{ technologies }} study={study} chooses={choose !== undefined} />
      <div className="tree">
        {columns.map((column, i) => (
          <ul key={i}>
            {column.map((i) => (
              <li key={i}><Row name={nameOf({ technologies }, i)} found={technologies[i]?.about != null} progress={study.progress[i]} goal={study.goal === i} picked={picked === i} onPick={() => { setPicked(i); setByHand(true) }} /></li>
            ))}
          </ul>
        ))}
      </div>
      {picked === null || !technologies[picked] ? <p className="quiet">{t.technologies.pick}</p> : <Detail key={picked} lore={{ technologies, materials }} study={study} of={picked} choose={choose} comes={byHand} />}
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

function Detail({ lore, study, of, choose, comes }: { lore: Pick<KnownLore, 'technologies' | 'materials'>; study: SeenStudy; of: number; choose: Choose | undefined; comes: boolean }) {
  const detail = useRef<HTMLDivElement>(null)
  useEffect(() => { if (comes) detail.current?.scrollIntoView({ block: 'nearest' }) }, [])
  const [technology, progress] = [lore.technologies[of], study.progress[of]]
  if (!technology || !progress) return null
  const { about, needs } = technology
  return (
    <div ref={detail} className="detail">
      <h3>{nameOf(lore, of)}</h3>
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
          <ul className="needs">{needs.map((need) => <li key={need}>{t.technologies.need(nameOf(lore, need), lore.technologies[need]?.about ? study.progress[need]?.standing : undefined)}</li>)}</ul>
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
