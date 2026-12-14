import { useSyncExternalStore } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api, getToken, onTokenChange, setToken } from '../../api/client'
import type { Role, Session, User } from '../../api/types'

export type LoginForm = { email: string; password: string }
export type SignupForm = LoginForm & { name: string; phone: string; role: Role }

export function useAuth() {
  const token = useSyncExternalStore(onTokenChange, getToken)
  const me = useQuery({
    queryKey: ['me', token],
    queryFn: () => api<User>('/me'),
    enabled: token !== null,
    staleTime: Infinity,
    retry: false,
  })

  return { user: token ? me.data : undefined, isLoading: token !== null && me.isPending }
}

export function useLogin() {
  const start = useStartSession()
  return useMutation({
    mutationFn: (form: LoginForm) =>
      api<Session>('/auth/login', { method: 'POST', body: { ...form, device_name: deviceName() } }),
    onSuccess: start,
  })
}

export function useSignup() {
  const start = useStartSession()
  return useMutation({
    mutationFn: (form: SignupForm) =>
      api<Session>('/auth/register', { method: 'POST', body: { ...form, device_name: deviceName() } }),
    onSuccess: start,
  })
}

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>('/auth/session', { method: 'DELETE' }),
    onSettled: () => {
      setToken(null)
      queryClient.clear()
    },
  })
}

// Caches the user before storing the token, so the guards see a logged-in user straight away.
function useStartSession() {
  const queryClient = useQueryClient()
  return (session: Session) => {
    queryClient.setQueryData(['me', session.token], session.user)
    setToken(session.token)
  }
}

// Labels this token in the user's device list, e.g. "Chrome on Windows".
function deviceName() {
  const ua = navigator.userAgent
  const browser = /Edg\//.test(ua)
    ? 'Edge'
    : /Firefox\//.test(ua)
      ? 'Firefox'
      : /Chrome\//.test(ua)
        ? 'Chrome'
        : /Safari\//.test(ua)
          ? 'Safari'
          : 'Browser'
  const os = /iPhone|iPad/.test(ua)
    ? 'iOS'
    : /Android/.test(ua)
      ? 'Android'
      : /Windows/.test(ua)
        ? 'Windows'
        : /Mac OS/.test(ua)
          ? 'macOS'
          : /Linux/.test(ua)
            ? 'Linux'
            : 'unknown device'
  return `${browser} on ${os}`
}
