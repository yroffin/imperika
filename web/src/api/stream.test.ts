import { expect, it } from 'vitest'
import { reader } from './stream'

it('cuts messages wherever the network cut them', () => {
  const text = 'event: welcome\ndata: {"a":"é\\n\\nb"}\n\nevent: news\ndata: {"b":2}\n\n'
  for (let cut = 0; cut <= text.length; cut++) {
    const read = reader()
    expect([...read(text.slice(0, cut)), ...read(text.slice(cut))]).toEqual([
      { name: 'welcome', data: { a: 'é\n\nb' } },
      { name: 'news', data: { b: 2 } },
    ])
  }
})
