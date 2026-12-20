import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig(({ mode }) => {
  const isDemo = mode === 'demo' || process.env.VITE_DEMO_SANDBOX === '1';
  return {
    base: isDemo ? './' : '/',
    define: {
      __PERCHFRAME_DEMO__: JSON.stringify(isDemo)
    },
    plugins: [svelte()],
    server: {
      allowedHosts: true,
      proxy: {
        '/api': 'http://127.0.0.1:8082'
      }
    },
    build: {
      target: 'es2020',
      cssTarget: 'chrome90',
      outDir: isDemo ? 'dist-demo' : 'dist',
      emptyOutDir: true
    }
  };
});
