import { useEffect, useRef, useState } from 'react'
import { pb, routes, sayPresent } from './client'
import type { Deck, KnownLore, KnownSpeed, KnownSystem, Mark, News, Seen, SeenCapsule, SeenDecision, SeenPerson, SeenPrinter, SeenSky, SeenStock, SeenStudy } from './contract'
import { followed } from './corners'
import { follow as followCrew } from './crew'
import { kept, rebuilt } from './deck'
import { waitAfter } from '../retry'
import { reader } from './stream'
import { keptMarks } from './tools'

/** Under the 30 seconds after which the server forgets a player. */
const PRESENCE_EVERY_MS = 10_000

export interface Live {
  /** The last world seen, null before the first welcome. */
  seen: Seen | null
  /** As it is now, the same one until something is built. */
  deck: Deck | null
  /** What those aboard are to make of it, the same one until another is ordered. */
  target: Deck | null
  /** The marks ordered with it, and those that show on the deck. The same lists until they change. */
  marks: readonly Mark[]
  painted: readonly Mark[]
  /** What never changes of the systems, all of them. */
  systems: readonly KnownSystem[]
  /** What never changes of the speeds, from the slowest. */
  speeds: readonly KnownSpeed[]
  /** The star and the planets around the ark, null during a jump. */
  sky: SeenSky | null
  /** Everyone aboard. */
  crew: readonly SeenPerson[]
  /** The printers that can be used, the same list until one changes. */
  printers: readonly SeenPrinter[]
  /** The capsules that can be used, away or not, the same list until one changes. */
  capsules: readonly SeenCapsule[]
  /** Where the cubes are, for each material. */
  stock: readonly SeenStock[]
  /** What may be known of all that the ark can make and learn, and what it studies. Null before the first welcome, the same ones until they change. */
  lore: KnownLore | null
  study: SeenStudy | null
  /** What waits for a choice of the players, the same list until it changes. */
  decisions: readonly SeenDecision[]
  connected: boolean
}

interface Options {
  /**
   * A player is present: the Vigil goes (ADR 0010). Their page only follows while it is visible, so that a forgotten
   * tab is not a presence. An observer follows all the time, and is never present.
   */
  as: 'player' | 'observer'
  /** The session was refused. */
  onRefused: () => void
  onWelcome?: () => void
  onNews?: (news: News) => void
}

/** Follows the world, and comes back by itself when the link is lost. */
export function useLive({ as, ...options }: Options): Live {
  const [live, setLive] = useState<Live>({ seen: null, deck: null, target: null, marks: [], painted: [], systems: [], speeds: [], sky: null, crew: [], printers: [], capsules: [], stock: [], lore: null, study: null, decisions: [], connected: false })
  const calls = useRef(options)
  useEffect(() => { calls.current = options })

  useEffect(() => {
    let link: AbortController | null = null
    let retry: ReturnType<typeof setTimeout> | undefined
    let failures = 0

    async function follow(signal: AbortSignal) {
      const answer = await fetch(`${routes}${as === 'observer' ? '/admin' : ''}/live`, { signal, headers: { Authorization: pb.authStore.token } })
      if (answer.status === 401 || answer.status === 403) return calls.current.onRefused()
      if (!answer.ok || !answer.body) throw new Error(`live: ${answer.status}`)
      if (as === 'player') sayPresent().catch(() => {}) // the next one will do
      const read = reader()
      const pieces = answer.body.pipeThrough(new TextDecoderStream()).getReader()
      for (;;) {
        const { done, value } = await pieces.read()
        if (done) throw new Error('live: ended')
        for (const message of read(value)) {
          failures = 0
          if (message.name === 'welcome') {
            const welcome = message.data
            setLive((last) => ({ ...welcome, deck: kept(last.deck, welcome.deck), target: kept(last.target, welcome.target), marks: keptMarks(last.marks, welcome.marks), painted: keptMarks(last.painted, welcome.painted), connected: true }))
            calls.current.onWelcome?.()
          } else {
            const news = message.data
            setLive((last) => ({ ...last, seen: news.seen, sky: news.sky, deck: last.deck && rebuilt(last.deck, news.built, news.things), target: news.target ?? last.target, marks: news.marks ?? last.marks, painted: news.painted ?? last.painted, crew: followCrew(last.crew, news.crew), printers: followed(last.printers, news.printers, news.gone), capsules: followed(last.capsules, news.capsules, news.dismantled), stock: news.stock ?? last.stock, lore: news.lore ?? last.lore, study: news.study ?? last.study, decisions: news.decisions ?? last.decisions }))
            calls.current.onNews?.(news)
          }
        }
      }
    }

    function start() {
      clearTimeout(retry)
      const mine = new AbortController()
      link = mine
      follow(mine.signal).catch(() => {
        if (mine.signal.aborted) return // left on purpose
        link = null
        setLive((last) => ({ ...last, connected: false }))
        retry = setTimeout(start, waitAfter(++failures))
      })
    }
    function stop() {
      clearTimeout(retry)
      link?.abort()
      link = null
      setLive((last) => ({ ...last, connected: false }))
    }

    const wanted = () => as === 'observer' || !document.hidden
    const onVisibility = () => {
      if (!wanted()) stop()
      else if (!link) start()
    }
    const presence = as === 'player' ? setInterval(() => { if (link && !document.hidden) sayPresent().catch(() => {}) }, PRESENCE_EVERY_MS) : undefined
    document.addEventListener('visibilitychange', onVisibility)
    if (wanted()) start()
    return () => {
      document.removeEventListener('visibilitychange', onVisibility)
      clearInterval(presence)
      stop()
    }
  }, [as])
  return live
}
