import { readdirSync, readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

const read = (path: string) => readFileSync(new URL(`../../../${path}`, import.meta.url), 'utf8')
const rows = read('CREDITS.md').split('\n').filter((line) => line.startsWith('| [')).map((line) => line.split('|').map((cell) => cell.trim()))

/** The files of the stars, and nothing else, may be under CC BY-SA (ADR 0022, ADR 0027). */
const SKIES = ['`web/src/render/sky.bin`', '`web/src/render/sky-hd136352.bin`']

/** CC0 or CC-BY, and CC BY-SA for the stars. */
function allowed(files: string, licence: string): boolean {
  if (/^\[(CC0|CC-BY)\]\(https:\/\/creativecommons\.org\//.test(licence)) return true
  return SKIES.includes(files) && licence === '[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)'
}

it('uses nothing but works named in the credits, under a licence allowed', () => {
  const credited = rows.map(([, , files = '']) => files.replaceAll('`', ''))
  const used = [...read('assets/crew/make.py').matchAll(/["/](system|suits)\/([\w{}[\]'/-]+)/g)].map(([, pack, rest]) => `${pack}/${rest}`)
  expect(used.length).toBeGreaterThan(5)
  const skies = readdirSync(import.meta.dirname).filter((file) => file.endsWith('.bin')).map((file) => `web/src/render/${file}`)
  expect(skies.map((file) => `\`${file}\``).sort()).toEqual([...SKIES].sort())
  expect([...used, ...skies].filter((file) => !credited.some((one) => file.startsWith(one)))).toEqual([])
  for (const [, work = '', files = '', author, licence = '', use] of rows) {
    expect(work).toContain('](https://')
    expect(author && use).toBeTruthy()
    expect(allowed(files, licence), work).toBe(true)
  }
})
it('allows CC BY-SA for the stars, and for nothing else', () => {
  const shareAlike = '[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)'
  for (const sky of SKIES) expect(allowed(sky, shareAlike)).toBe(true)
  expect(allowed('`web/src/render/sky-another.bin`', shareAlike)).toBe(false)
  expect(allowed('`suits/another`', shareAlike)).toBe(false)
  expect(allowed('`web/src/render/sky.bin`, `suits/another`', shareAlike)).toBe(false)
  expect(allowed('`web/src/render/sky.bin`', '[CC BY-NC-SA](https://creativecommons.org/licenses/by-nc-sa/4.0/)')).toBe(false)
})
