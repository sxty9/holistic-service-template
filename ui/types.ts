// Shapes returned by the backend under /api/services/myservice/.

export interface Info {
  service: string;
  version: string;
  user: string;
  isAdmin: boolean;
}

export interface PrivilegedData {
  secret: string;
  for: string;
}
