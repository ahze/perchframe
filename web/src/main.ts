import { mount } from 'svelte';
import './app.css';

declare const __PERCHFRAME_DEMO__: boolean;

async function boot() {
  if (__PERCHFRAME_DEMO__) {
    const m = window.location.pathname.match(/^(.*\/demo)(?:\/|$)/);
    const routeBase = m ? m[1] : '';
    const { installDemoSandbox } = await import('./lib/demoSandbox');
    installDemoSandbox(routeBase);
  }
  const { default: App } = await import('./App.svelte');
  mount(App, {
    target: document.getElementById('app')!
  });
}

void boot();
