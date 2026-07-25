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
  useT,
  userHasRight,
  type ServiceContextProps,
} from '@holistic/ui';
import type { Info, PrivilegedData } from './types';

// Backs permissions/myservice.json → demo:access, and internal/rights.GroupDemo on the
// backend. The shell resolves groups from Linux; admins always pass. Keep all three in sync.
const DEMO_RIGHT = 'hp_myservice_demo';

export function Dashboard({ user, api, ui }: ServiceContextProps) {
  const t = useT();
  const info = useLiveQuery<Info>(() => api.get<Info>('info'), 10000);
  const canAccess = userHasRight(user, DEMO_RIGHT);

  return (
    <Stack gap={4}>
      <Panel title={t('myservice.panelService')} className="p-4">
        {info.data ? (
          <Stack gap={2}>
            <Stack direction="row" align="center" gap={2}>
              <Text weight="semibold">{info.data.service}</Text>
              <Badge variant="neutral">v{info.data.version}</Badge>
              {info.data.isAdmin && <Badge variant="accent">{t('myservice.admin')}</Badge>}
            </Stack>
            <Text color="secondary">{t('myservice.signedInAs', { user: info.data.user })}</Text>
          </Stack>
        ) : (
          <Text color={info.loading ? 'secondary' : 'danger'}>
            {info.loading ? t('myservice.loading') : t('myservice.infoError')}
          </Text>
        )}
      </Panel>

      {canAccess ? (
        <PrivilegedPanel api={api} ui={ui} />
      ) : (
        <Panel title={t('myservice.panelPrivileged')} className="p-4">
          <Text color="secondary">{t('myservice.needRight')}</Text>
        </Panel>
      )}
    </Stack>
  );
}

function PrivilegedPanel({ api, ui }: Pick<ServiceContextProps, 'api' | 'ui'>) {
  const t = useT();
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
      ui.toast({ title: t('myservice.saveFailed'), description: (e as Error).message, variant: 'error' });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title={t('myservice.panelNotes')} className="p-4">
      <Stack gap={3}>
        <Stack direction="row" gap={2} align="center">
          <Input
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && addNote()}
            placeholder={t('myservice.notePlaceholder')}
          />
          <Button variant="primary" loading={busy} disabled={!text.trim()} onClick={addNote}>
            {t('myservice.addNote')}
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
          <Text color="secondary">{data.loading ? t('myservice.loading') : t('myservice.noNotes')}</Text>
        )}
      </Stack>
    </Panel>
  );
}
