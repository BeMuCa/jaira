// The browser's own install offer, kept until the sidebar's 'Install app' is
// pressed. beforeinstallprompt exists in Chrome and Edge only; elsewhere the
// item never shows.
interface InstallPrompt extends Event {
  prompt(): Promise<unknown>;
}

export const install = $state<{ prompt: InstallPrompt | null }>({ prompt: null });

addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault();
  install.prompt = e as InstallPrompt;
});
addEventListener('appinstalled', () => {
  install.prompt = null;
});

export async function installApp() {
  const p = install.prompt;
  if (!p) return;
  // One prompt serves one answer; a dismissed one comes again with the next
  // beforeinstallprompt.
  install.prompt = null;
  await p.prompt();
}

export function registerWorker() {
  if ('serviceWorker' in navigator) {
    navigator.serviceWorker.register('/sw.js').catch(() => {
      // Not installable then; the board itself does not need it.
    });
  }
}
