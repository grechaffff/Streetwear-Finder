import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

// API proxy target можно переопределить через VITE_API_TARGET в web/.env.local
// (например, если локально бэк висит на :8081 из-за занятого 8080).
// Без переопределения — стандарт :8080.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '');
  const apiTarget = env.VITE_API_TARGET || 'http://localhost:8080';

  return {
    plugins: [react()],
    base: '/app/',
    server: {
      host: '0.0.0.0',
      port: 4173,
      proxy: {
        '/api': {
          target: apiTarget,
          changeOrigin: true,
        },
      },
    },
  };
});
