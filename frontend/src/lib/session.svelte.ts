import { authApi } from '../services/api';
import { setCsrf, setUnauthorizedHandler } from './http';
import type { User } from '../types';

export const session = $state<{ user: User | null; loading: boolean }>({ user: null, loading: true });

function clear() {
  session.user = null;
  setCsrf('');
}

setUnauthorizedHandler(clear);

export async function restoreSession() {
  try {
    const s = await authApi.me();
    setCsrf(s.csrf_token);
    session.user = s.user;
  } catch {
    clear();
  } finally {
    session.loading = false;
  }
}

export async function signIn(username: string, password: string) {
  const s = await authApi.login(username, password);
  setCsrf(s.csrf_token);
  session.user = s.user;
}

export async function signOut() {
  try {
    await authApi.logout();
  } finally {
    clear();
  }
}
