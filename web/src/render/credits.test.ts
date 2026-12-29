import { readdirSync, readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

const read = (path: string) => readFileSync(new URL(`../../../${path}`, import.meta.url), 'utf8')
const rows = read('CREDITS.md').split('\n').filter((line) => line.startsWith('| [')).map((line) => line.split('|').map((cell) => cell.trim()))

/** The folder of the stars, and nothing else, may be under CC BY-SA (ADR 0038). */
const SKIES = 'web/src/render/skies/'

/** CC0 or CC-BY, and CC BY-SA for the stars. */
function allowed(files: string, licence: string): boolean {
  if (/^\[(CC0|CC-BY)\]\(https:\/\/creativecommons\.org\//.test(licence)) return true
  return files === `\`${SKIES}\`` && licence === '[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)'
}

it('uses nothing but works named in the credits, under a licence allowed', () => {
  const credited = rows.map(([, , files = '']) => files.replaceAll('`', ''))
  const used = [...read('assets/crew/make.py').matchAll(/["/](system|suits)\/([\w{}[\]'/-]+)/g)].map(([, pack, rest]) => `${pack}/${rest}`)
  expect(used.length).toBeGreaterThan(5)
  const skies = readdirSync(import.meta.dirname, { recursive: true, encoding: 'utf8' }).filter((file) => file.endsWith('.bin')).map((file) => `web/src/render/${file}`)
  expect(skies.length).toBeGreaterThan(0)
  expect(skies.filter((file) => !file.startsWith(SKIES))).toEqual([])
  // Nothing else is in that folder: all that is there is under its licence.
  expect(readdirSync(new URL('skies/', import.meta.url)).filter((file) => !/^[a-z0-9_]+\.bin$/.test(file))).toEqual([])
  expect([...used, ...skies].filter((file) => !credited.some((one) => file.startsWith(one)))).toEqual([])
  for (const [, work = '', files = '', author, licence = '', use] of rows) {
    expect(work).toContain('](https://')
    expect(author && use).toBeTruthy()
    expect(allowed(files, licence), work).toBe(true)
  }
})
it('allows CC BY-SA for the stars, and for nothing else', () => {
  const shareAlike = '[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)'
  expect(allowed('`web/src/render/skies/`', shareAlike)).toBe(true)
  for (const other of ['`web/src/render/another.bin`', '`web/src/render/`', '`web/src/render/skies.json`']) expect(allowed(other, shareAlike)).toBe(false)
  expect(allowed('`suits/another`', shareAlike)).toBe(false)
  expect(allowed('`web/src/render/skies/`, `suits/another`', shareAlike)).toBe(false)
  expect(allowed('`web/src/render/skies/`', '[CC BY-NC-SA](https://creativecommons.org/licenses/by-nc-sa/4.0/)')).toBe(false)
})
