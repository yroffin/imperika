import PocketBase, { ClientResponseError } from 'pocketbase'
import type { DecisionRequest, Draft, DraftRequest, Forecast, ForecastRequest, Gesture, Me, OrderKind, OrderRequest, Told } from './contract'

export const pb = new PocketBase('/')
pb.autoCancellation(false)

export const routes = '/api/imperika'

/** True when the session is no longer worth anything: the page must ask to sign in again. */
export const isRefused = (error: unknown) => error instanceof ClientResponseError && (error.status === 401 || error.status === 403)

const get = <T>(path: string, query?: Record<string, string>) => pb.send<T>(routes + path, { method: 'GET', query })
const post = <T>(path: string, body?: object) => pb.send<T>(routes + path, { method: 'POST', body })

export const fetchMe = () => get<Me>('/me')
/** Tells the world that a player is watching. The server forgets it after 30 seconds. */
export const sayPresent = () => post<void>('/presence')

/** The latest events under a number, the last one first, with the choices of a room or of a work, or without. */
export const fetchJournal = (choices: boolean, before?: number) =>
  get<Told[]>('/admin/journal', { ...(choices && { choices: '1' }), ...(before !== undefined && { before: String(before) }) })
export const sendOrder = (kind: OrderKind) => post<void>('/admin/orders', { kind } satisfies OrderRequest)
/** What a player decides. */
export const decide = (request: DecisionRequest) => post<void>('/orders', request)
/** What the target would become with these strokes. It changes nothing. */
export const tryStrokes = (strokes: readonly Gesture[]) => post<Draft>('/draft', { strokes } satisfies DraftRequest)
export const fetchForecast = (days: number) => post<Forecast>('/admin/forecast', { days } satisfies ForecastRequest)
