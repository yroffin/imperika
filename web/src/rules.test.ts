// The rules on texts and colours (ADR 0008), checked on the sources.
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it } from 'vitest'

const withoutComments = (code: string) => code.replace(/\/\*[\s\S]*?\*\/|(?<!:)\/\/.*$/gm, '')

function violations(file: string, source: string): string[] {
  const code = withoutComments(source)
  const found: string[] = []
  if (!file.endsWith('i18n.ts') && /[À-ÖØ-öø-ÿ]/.test(code)) found.push(`${file} holds a French text: i18n.ts`)
  if (!file.endsWith('theme.css') && /#[0-9a-f]{3,8}\b|\b0x[0-9a-f]{6}\b|\brgba?\(|\bhsla?\(/i.test(code)) found.push(`${file} holds a colour: theme.css`)
  if (/^render\//.test(file) && /from 'react/.test(code)) found.push(`${file} uses React: the 3D view does not know the panels`)
  return found
}

it('is respected by every file', () => {
  const files = readdirSync(import.meta.dirname, { recursive: true, encoding: 'utf8' }).filter((file) => /\.(tsx?|css)$/.test(file) && !/\.test\./.test(file))
  expect(files.length).toBeGreaterThan(10)
  expect(files.flatMap((file) => violations(file, readFileSync(join(import.meta.dirname, file), 'utf8')))).toEqual([])
})
it.each([
  ['screens/a.tsx', "const label = 'Équipage'"],
  ['index.css', 'a { color: #fff }'],
  ['render/b.ts', 'const red = 0xff0000'],
  ['render/c.ts', "import { useState } from 'react'"],
])('catches a violation in %s', (file, source) => {
  expect(violations(file, source)).toHaveLength(1)
})
