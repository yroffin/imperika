import { ShaderLib, Texture, type WebGLProgramParametersWithUniforms, type WebGLRenderer } from 'three'
import { expect, it } from 'vitest'
import { shining } from './shine'

const compiled = (person: boolean, { vertexShader, fragmentShader } = ShaderLib.standard) => {
  const shader = { vertexShader, fragmentShader } as WebGLProgramParametersWithUniforms
  shining(new Texture(), person).onBeforeCompile(shader, null as unknown as WebGLRenderer)
  return shader
}

it.each([true, false])('tells the shader of this version of Three.js how each point shines (person: %s)', (person) => {
  const { vertexShader, fragmentShader } = compiled(person)
  expect(vertexShader).toContain('vFinish = finish;')
  for (const one of ['x', 'y', 'z']) expect(fragmentShader).toContain(`vFinish.${one}`)
  for (const one of ['skinTone', 'hairTone', 'haircut', 'stride', 'walk(walked']) expect(vertexShader.includes(one)).toBe(person)
})
it('keeps one program for the humans and another for the robots', () => {
  const key = (person: boolean) => shining(new Texture(), person).customProgramCacheKey()
  expect(key(true)).not.toBe(key(false))
})
it('says so when Three.js changes', () => {
  expect(() => compiled(false, { ...ShaderLib.standard, vertexShader: '', fragmentShader: '' })).toThrow('Three.js changed')
})
