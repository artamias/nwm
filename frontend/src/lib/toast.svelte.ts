export interface Toast {
  id: number;
  kind: 'success' | 'error' | 'info';
  message: string;
}

export const toasts = $state<Toast[]>([]);
let next = 1;

function push(kind: Toast['kind'], message: string, ms: number) {
  const id = next++;
  toasts.push({ id, kind, message });
  setTimeout(() => dismiss(id), ms);
}

export function dismiss(id: number) {
  const i = toasts.findIndex((t) => t.id === id);
  if (i >= 0) toasts.splice(i, 1);
}

export const toast = {
  success: (m: string) => push('success', m, 4000),
  info: (m: string) => push('info', m, 4000),
  error: (m: string) => push('error', m, 8000),
};
