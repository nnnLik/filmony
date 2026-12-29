import { microFunPools } from '../copy/ru'

export type MicroFunPoolKey = keyof typeof microFunPools

export const MICRO_FUN_POOLS: Record<MicroFunPoolKey, readonly string[]> = microFunPools

export function getMicroFunPool(key: MicroFunPoolKey): readonly string[] {
  return MICRO_FUN_POOLS[key]
}
