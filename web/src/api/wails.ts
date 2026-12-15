const DESKTOP_RUNTIME_URL = '/wails/runtime.js';

export function isWailsOrigin(): boolean {
  return location.hostname === 'wails.localhost' || location.protocol === 'wails:';
}

interface WailsRuntime {
  Call: { ByName: (methodName: string, ...args: unknown[]) => Promise<unknown> };
}

let runtime: Promise<WailsRuntime> | null = null;

function loadDesktopRuntime(): Promise<WailsRuntime> {
  runtime ??= (import(/* @vite-ignore */ DESKTOP_RUNTIME_URL) as Promise<WailsRuntime>).catch(
    (err: unknown) => {
      runtime = null;
      throw err;
    },
  );
  return runtime;
}

export async function wailsPickFolder(): Promise<string | null> {
  const { Call } = await loadDesktopRuntime();
  const path = await Call.ByName('main.App.PickFolder');
  return typeof path === 'string' && path !== '' ? path : null;
}
