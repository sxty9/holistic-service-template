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

    // Access-gated panel (shown when the caller lacks the right)
    'myservice.panelPrivileged': 'Privileged area',
    'myservice.needRight':
      'You need the “Access privileged data” right. An admin can grant it per user in the Rights (privleg) service.',

    // Notes panel (the rights-gated data pool)
    'myservice.panelNotes': 'Your notes',
    'myservice.notePlaceholder': 'Write a note…',
    'myservice.addNote': 'Add',
    'myservice.noNotes': 'No notes yet.',
    'myservice.saveFailed': 'Could not save the note',
  },
});
