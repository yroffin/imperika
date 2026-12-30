/** A share of something, from 0 to 100, as a bar: the number is always written beside it. */
export function Gauge({ of, tells }: { of: number; tells: 'hunger' | 'fatigue' | 'morale' | 'studied' }) {
  return <span className="gauge" aria-hidden="true"><span className={tells} style={{ width: `${Math.min(100, Math.max(0, of))}%` }} /></span>
}
