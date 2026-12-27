import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

const read = (path: string) => readFileSync(new URL(`../../../${path}`, import.meta.url), 'utf8')
const rows = read('CREDITS.md').split('\n').filter((line) => line.startsWith('| [')).map((line) => line.split('|').map((cell) => cell.trim()))

it('uses nothing but works named in the credits, under CC0 or CC-BY', () => {
  const credited = rows.map(([, , files = '']) => files.replaceAll('`', ''))
  const used = [...read('assets/crew/make.py').matchAll(/["/](system|suits)\/([\w{}[\]'/-]+)/g)].map(([, pack, rest]) => `${pack}/${rest}`)
  expect(used.length).toBeGreaterThan(5)
  expect(used.filter((file) => !credited.some((one) => file.startsWith(one)))).toEqual([])
  for (const [, work = '', , author, licence = '', use] of rows) {
    expect(work).toContain('](https://')
    expect(author && use).toBeTruthy()
    expect(licence).toMatch(/^\[(CC0|CC-BY)\]\(https:\/\/creativecommons\.org\//)
  }
})
