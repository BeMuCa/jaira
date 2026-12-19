// Header state that lives in the shell only. What the filter text and the
// needs-me toggle do to the board is the filter ticket's (YWGZM3).
export const shell = $state({ filter: '', needsMe: false });

// The browser's install prompt, kept for the sidebar's "Install app".
interface InstallPrompt extends Event {
  prompt(): Promise<void>;
}
export const install = $state<{ event: InstallPrompt | null }>({ event: null });

addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault();
  install.event = e as InstallPrompt;
});
addEventListener('appinstalled', () => (install.event = null));

export async function installApp() {
  const e = install.event;
  install.event = null;
  await e?.prompt();
}
