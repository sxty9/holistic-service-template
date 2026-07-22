import { useState } from 'react';
import {
  Badge,
  Button,
  Divider,
  Input,
  Panel,
  Stack,
  Text,
  useLiveQuery,
  userHasRight,
  type ServiceContextProps,
} from '@holistic/ui';
import type { Info, PrivilegedData } from './types';

// Backs permissions/myservice.json → demo:access, and internal/rights.GroupDemo on the
// backend. The shell resolves groups from Linux; admins always pass. Keep all three in sync.
const DEMO_RIGHT = 'hp_myservice_demo';

export function Dashboard({ user, api, ui }: ServiceContextProps) {
  const info = useLiveQuery<Info>(() => api.get<Info>('info'), 10000);
  const canAccess = userHasRight(user, DEMO_RIGHT);

  return (
    <Stack gap={4}>
      <Panel title="Service" className="p-4">
        {info.data ? (
          <Stack gap={2}>
            <Stack direction="row" align="center" gap={2}>
              <Text weight="semibold">{info.data.service}</Text>
              <Badge variant="neutral">v{info.data.version}</Badge>
              {info.data.isAdmin && <Badge variant="accent">admin</Badge>}
            </Stack>
            <Text color="secondary">Signed in as {info.data.user}.</Text>
          </Stack>
        ) : (
          <Text color={info.loading ? 'secondary' : 'danger'}>
            {info.loading ? 'Loading…' : 'Could not load service info.'}
          </Text>
        )}
      </Panel>

      {canAccess ? (
        <PrivilegedPanel api={api} ui={ui} />
      ) : (
        <Panel title="Privileged area" className="p-4">
          <Text color="secondary">
            You need the “Access privileged data” right. An admin can grant it per user in the
            Rights (privleg) service.
          </Text>
        </Panel>
      )}
    </Stack>
  );
}

function PrivilegedPanel({ api, ui }: Pick<ServiceContextProps, 'api' | 'ui'>) {
  const data = useLiveQuery<PrivilegedData>(() => api.get<PrivilegedData>('data'), 10000);
  const [text, setText] = useState('');
  const [busy, setBusy] = useState(false);
  const notes = data.data?.notes ?? [];

  async function addNote() {
    const note = text.trim();
    if (!note || busy) return;
    setBusy(true);
    try {
      // The write is atomic on the backend: it lands whole or leaves the pool untouched.
      await api.post('action', { note });
      setText('');
      data.refresh();
    } catch (e) {
      ui.toast({ title: 'Could not save the note', description: (e as Error).message, variant: 'error' });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title="Your notes" className="p-4">
      <Stack gap={3}>
        <Stack direction="row" gap={2} align="center">
          <Input
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && addNote()}
            placeholder="Write a note…"
          />
          <Button variant="primary" loading={busy} disabled={!text.trim()} onClick={addNote}>
            Add
          </Button>
        </Stack>
        <Divider />
        {notes.length > 0 ? (
          <Stack gap={2}>
            {notes.map((n) => (
              <Stack key={n.id} direction="row" justify="between" align="center" gap={3}>
                <Text truncate>{n.text}</Text>
                <Text variant="caption" color="tertiary">
                  {new Date(n.created * 1000).toLocaleString()}
                </Text>
              </Stack>
            ))}
          </Stack>
        ) : (
          <Text color="secondary">{data.loading ? 'Loading…' : 'No notes yet.'}</Text>
        )}
      </Stack>
    </Panel>
  );
}
