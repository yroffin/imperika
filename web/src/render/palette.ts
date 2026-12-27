import { Color } from 'three'

/** A colour of theme.css. A missing one is an error, not black. */
export function themeColour(name: string): Color {
  const value = getComputedStyle(document.documentElement).getPropertyValue(`--color-${name}`).trim()
  if (!value) throw new Error(`--color-${name} is missing from theme.css`)
  return new Color(value)
}
