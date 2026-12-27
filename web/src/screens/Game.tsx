import { useEffect, useRef, useState } from 'react'
import type { Me } from '../api/contract'
import { useLive } from '../api/live'
import { t } from '../i18n'
import { View } from '../render/view'

export function Game({ me, version, onRefused }: { me: Me; version: string; onRefused: () => void }) {
  const live = useLive({ as: 'player', onRefused })
  const canvas = useRef<HTMLCanvasElement>(null)
  const last = useRef(live)
  useEffect(() => { last.current = live })
  const [broken, setBroken] = useState(false)

  const { deck, seen, connected } = live
  useEffect(() => {
    if (!deck || !canvas.current) return
    let view: View
    try {
      view = new View(canvas.current, deck)
    } catch (error) {
      console.error(error)
      setBroken(true)
      return
    }
    let before = performance.now()
    let request = requestAnimationFrame(function image(now) {
      const world = last.current.seen
      if (world) view.show(world.vigil, Math.max(0, now - before) / 1000)
      before = now
      request = requestAnimationFrame(image)
    })
    return () => {
      cancelAnimationFrame(request)
      view.dispose()
    }
  }, [deck === null]) // the plan of the ship does not change yet: a new welcome must not build the view again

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
          <span role="status" className="quiet">{connected ? '' : seen ? t.lost : t.connecting}</span>
        </div>
        {broken ? <p className="panel message">{t.noWebGL}</p> : <p className="quiet help">{t.help}</p>}
      </div>
    </>
  )
}
