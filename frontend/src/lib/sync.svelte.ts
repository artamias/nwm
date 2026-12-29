import { dashboardApi, nginxApi } from '../services/api';
import { ApiError } from './http';
import { toast } from './toast.svelte';
import type { Deployment } from '../types';

// Shared state for the "Apply changes" flow. Pages bump `version` after any change
// so the header badge and the dashboard reload.
export const sync = $state({
  pending: 0,
  applying: false,
  version: 0,
  failure: null as { message: string } | null,
});

export async function refreshPending() {
  try {
    sync.pending = (await dashboardApi.get()).pending_domains;
  } catch {
    /* the page itself reports load errors */
  }
}

export function changed() {
  sync.version++;
  refreshPending();
}

export async function applyChanges(): Promise<Deployment | null> {
  if (sync.applying) return null;
  sync.applying = true;
  try {
    const dep = await nginxApi.apply();
    toast.success(`Applied: ${dep.changed_count} of ${dep.domains_count} include files changed, Nginx reloaded.`);
    for (const w of dep.warnings ?? []) toast.info(w);
    return dep;
  } catch (e) {
    sync.failure = { message: e instanceof ApiError ? e.message : String(e) };
    return null;
  } finally {
    sync.applying = false;
    changed();
  }
}
