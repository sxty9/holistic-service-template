import { useState } from 'react';
import {
  Badge,
  Button,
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
  const [busy, setBusy] = useState(false);

  async function runAction() {
    const ok = await ui.confirm({
      title: 'Run the example action?',
      description: 'Calls the rights-gated POST endpoint (with CSRF) on the backend.',
      confirmLabel: 'Run',
    });
    if (!ok) return;
    setBusy(true);
    try {
      await api.post('action', { note: 'hello from the template' });
      ui.toast({ title: 'Action complete', variant: 'success' });
    } catch (e) {
      ui.toast({ title: 'Action failed', description: (e as Error).message, variant: 'error' });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title="Privileged area" className="p-4">
      <Stack gap={3}>
        <Text color="secondary">
          {data.data ? data.data.secret : data.loading ? 'Loading…' : 'No data.'}
        </Text>
        <Stack direction="row">
          <Button variant="primary" loading={busy} onClick={runAction}>
            Run example action
          </Button>
        </Stack>
      </Stack>
    </Panel>
  );
}
