import { createContext } from 'react'

export type AuthActions = {
  completeLogin: () => void
  completeGatePending: (displayName?: string) => void
}

export const AuthActionsContext = createContext<AuthActions | null>(null)
