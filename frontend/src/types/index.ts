export interface User {
  id: number;
  username: string;
}
export interface SessionPayload {
  user: User;
  csrf_token: string;
}
export interface DomainRef {
  id: number;
  name: string;
}
export interface IPRecord {
  id: number;
  address: string;
  description: string;
  enabled: boolean;
  domains: DomainRef[];
  created_at: string;
  updated_at: string;
}
export interface IPInput {
  address: string;
  description: string;
  enabled: boolean;
  domain_ids: number[];
}
export interface Domain {
  id: number;
  name: string;
  include_path: string;
  enabled: boolean;
  ip_count: number;
  created_at: string;
  updated_at: string;
}
export interface DomainInput {
  name: string;
  include_path: string;
  enabled: boolean;
}
export interface Deployment {
  id: number;
  created_at: string;
  username: string;
  status: 'success' | 'failed';
  domains_count: number;
  changed_count: number;
  error: string;
  output: string;
  warnings?: string[];
}
export interface DashboardData {
  total_ips: number;
  active_ips: number;
  total_domains: number;
  enabled_domains: number;
  pending_domains: number;
  deploy_in_progress: boolean;
  last_success: Deployment | null;
  last_deployment: Deployment | null;
}
export interface NginxStatus {
  config_ok: boolean;
  output: string;
  checked_at: string;
  deploy_in_progress: boolean;
}
export interface FilePreview {
  domain: string;
  path: string;
  content: string;
  exists: boolean;
  in_sync: boolean;
}
export interface AuditLog {
  id: number;
  created_at: string;
  username: string;
  action: string;
  ip_address: string;
  domain: string;
  status: string;
  details: string;
}
export interface AppSettings {
  whitelist_dir: string;
  test_command: string;
  reload_command: string;
  session_ttl_hours: number;
}
