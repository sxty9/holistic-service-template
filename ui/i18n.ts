// Messages for this service, authored in English (US) — the canonical source. Registered
// on import (see index.tsx); the holistic SDK owns the i18n machinery (registerMessages +
// useT), so every service consumes one shared engine instead of hardcoding strings. German
// and Japanese are added downstream by the nightly translation run. The shell shows the
// localized `service.<id>` label in the sidebar, falling back to the plugin's displayName.
import { registerMessages } from '@holistic/ui';

registerMessages({
  'en-US': {
    'service.myservice': 'My Service',

    // Service panel
    'myservice.panelService': 'Service',
    'myservice.admin': 'admin',
    'myservice.signedInAs': 'Signed in as {user}.',
    'myservice.loading': 'Loading…',
    'myservice.infoError': 'Could not load service info.',

    // Privileged panel
    'myservice.panelPrivileged': 'Privileged area',
    'myservice.needRight':
      'You need the “Access privileged data” right. An admin can grant it per user in the Rights (privleg) service.',
    'myservice.noData': 'No data.',
    'myservice.runAction': 'Run example action',
    'myservice.confirmTitle': 'Run the example action?',
    'myservice.confirmDesc': 'Calls the rights-gated POST endpoint (with CSRF) on the backend.',
    'myservice.confirmRun': 'Run',
    'myservice.actionOk': 'Action complete',
    'myservice.actionFailed': 'Action failed',
  },
});
