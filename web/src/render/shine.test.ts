import { ShaderLib, Texture, type WebGLProgramParametersWithUniforms, type WebGLRenderer } from 'three'
import { expect, it } from 'vitest'
import { shining } from './shine'

const compiled = ({ vertexShader, fragmentShader } = ShaderLib.standard) => {
  const shader = { vertexShader, fragmentShader } as WebGLProgramParametersWithUniforms
  shining(new Texture()).onBeforeCompile(shader, null as unknown as WebGLRenderer)
  return shader
}

it('tells the shader of this version of Three.js how each point shines', () => {
  const { vertexShader, fragmentShader } = compiled()
  expect(vertexShader).toContain('vFinish = finish;')
  for (const one of ['x', 'y', 'z']) expect(fragmentShader).toContain(`vFinish.${one}`)
})
it('says so when Three.js changes', () => {
  expect(() => compiled({ ...ShaderLib.standard, vertexShader: '', fragmentShader: '' })).toThrow('Three.js changed')
})
