import { useState } from 'react';
import {
  Badge,
  Button,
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
  const [busy, setBusy] = useState(false);

  async function runAction() {
    const ok = await ui.confirm({
      title: t('myservice.confirmTitle'),
      description: t('myservice.confirmDesc'),
      confirmLabel: t('myservice.confirmRun'),
    });
    if (!ok) return;
    setBusy(true);
    try {
      await api.post('action', { note: 'hello from the template' });
      ui.toast({ title: t('myservice.actionOk'), variant: 'success' });
    } catch (e) {
      ui.toast({ title: t('myservice.actionFailed'), description: (e as Error).message, variant: 'error' });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title={t('myservice.panelPrivileged')} className="p-4">
      <Stack gap={3}>
        <Text color="secondary">
          {data.data ? data.data.secret : data.loading ? t('myservice.loading') : t('myservice.noData')}
        </Text>
        <Stack direction="row">
          <Button variant="primary" loading={busy} onClick={runAction}>
            {t('myservice.runAction')}
          </Button>
        </Stack>
      </Stack>
    </Panel>
  );
}
