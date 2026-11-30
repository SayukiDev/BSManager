export * from '../../bindings/BSManager/internal/app/app'
export type * as service from '../../bindings/BSManager/internal/service'
export type * as settings from '../../bindings/BSManager/settings'

/** バインディングの reject 値を表示用の文字列に正規化する */
export function toError(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return String(e)
}
