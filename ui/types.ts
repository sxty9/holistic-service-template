// Shapes returned by the backend under /api/services/myservice/.

export interface Info {
  service: string;
  version: string;
  user: string;
  isAdmin: boolean;
}

// One record held in the service's data pool (internal/store), owned by its creator.
export interface Note {
  id: string;
  text: string;
  created: number;
}

// The rights-gated read: the caller's own notes, newest first.
export interface PrivilegedData {
  for: string;
  notes: Note[];
}
