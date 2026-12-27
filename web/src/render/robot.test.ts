import { Color, ShaderLib, Texture, type WebGLProgramParametersWithUniforms, type WebGLRenderer } from 'three'
import { expect, it } from 'vitest'
import { robotBody, robotMaterial } from './robot'

const body = robotBody(() => new Color())
const finish = body.getAttribute('finish')
const position = body.getAttribute('position')

it('stays light enough to draw everyone', () => {
  expect((body.index?.count ?? Infinity) / 3).toBeLessThanOrEqual(3000)
})
it('has a face: its light is at the front and on the top, never at the back', () => {
  let shining = 0
  for (let i = 0; i < finish.count; i++) {
    if (finish.getZ(i) < 1) continue
    shining++
    expect(position.getZ(i) > 0.05 || position.getY(i) > 0.36).toBe(true)
  }
  expect(shining).toBeGreaterThan(20)
})
it('has parts that shine and parts that do not', () => {
  const metal = new Set(Array.from({ length: finish.count }, (_, i) => finish.getY(i)))
  expect(metal.size).toBeGreaterThan(2)
})
it('tells the shader of this version of Three.js how each point shines', () => {
  const { vertexShader, fragmentShader } = ShaderLib.standard
  const shader = { vertexShader, fragmentShader } as WebGLProgramParametersWithUniforms
  robotMaterial(new Texture()).onBeforeCompile(shader, null as unknown as WebGLRenderer)
  expect(shader.vertexShader).toContain('vFinish = finish;')
  for (const one of ['x', 'y', 'z']) expect(shader.fragmentShader).toContain(`vFinish.${one}`)
  expect(() => robotMaterial(new Texture()).onBeforeCompile({ vertexShader: '', fragmentShader: '' } as WebGLProgramParametersWithUniforms, null as unknown as WebGLRenderer)).toThrow('Three.js changed')
})
