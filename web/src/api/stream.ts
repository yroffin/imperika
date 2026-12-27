import type { News, Welcome } from './contract'

export type Message = { name: 'welcome'; data: Welcome } | { name: 'news'; data: News }

/** Cuts a stream of server-sent events into messages. What is not complete waits for the next piece. */
export function reader(): (piece: string) => Message[] {
  let waiting = ''
  return (piece) => {
    waiting += piece
    const parts = waiting.split('\n\n')
    waiting = parts.pop() ?? ''
    return parts.map((part) => {
      const [name, data] = part.split('\n')
      return { name: name?.replace('event: ', ''), data: JSON.parse(data?.replace('data: ', '') ?? '') } as Message
    })
  }
}
