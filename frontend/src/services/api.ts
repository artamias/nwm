import { request } from '../lib/http';
import type {
  AppSettings, AuditLog, DashboardData, Deployment, Domain, DomainInput, FilePreview,
  IPInput, IPRecord, NginxStatus, SessionPayload,
} from '../types';

const data = async <T>(p: Promise<{ data: T }>) => (await p).data;

export const authApi = {
  login: (username: string, password: string) =>
    data<SessionPayload>(request('POST', '/auth/login', { username, password })),
  logout: () => request('POST', '/auth/logout'),
  me: () => data<SessionPayload>(request('GET', '/auth/me')),
  changePassword: (current_password: string, new_password: string) =>
    request('PUT', '/auth/password', { current_password, new_password }),
};

export const dashboardApi = {
  get: () => data<DashboardData>(request('GET', '/dashboard')),
  settings: () => data<AppSettings>(request('GET', '/settings')),
};

export const ipApi = {
  list: () => data<IPRecord[]>(request('GET', '/ips')),
  create: (v: IPInput) => data<IPRecord>(request('POST', '/ips', v)),
  update: (id: number, v: IPInput) => data<IPRecord>(request('PUT', `/ips/${id}`, v)),
  remove: (id: number) => request('DELETE', `/ips/${id}`),
};

export const domainApi = {
  list: () => data<Domain[]>(request('GET', '/domains')),
  create: (v: DomainInput) => data<Domain>(request('POST', '/domains', v)),
  update: (id: number, v: DomainInput) => data<Domain>(request('PUT', `/domains/${id}`, v)),
  remove: (id: number) => request('DELETE', `/domains/${id}`),
};

export const nginxApi = {
  status: () => data<NginxStatus>(request('GET', '/nginx/status')),
  preview: () => data<FilePreview[]>(request('GET', '/nginx/preview')),
  apply: () => data<Deployment>(request('POST', '/nginx/apply')),
  history: (limit = 10) => data<Deployment[]>(request('GET', `/nginx/history?limit=${limit}`)),
};

export const auditApi = {
  list: async (limit: number, offset: number, q: string) => {
    const r = await request<{ data: AuditLog[]; total: number }>(
      'GET',
      `/audit-logs?limit=${limit}&offset=${offset}&q=${encodeURIComponent(q)}`,
    );
    return { items: r.data, total: r.total };
  },
};
