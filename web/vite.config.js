import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';
// API proxy target можно переопределить через VITE_API_TARGET в web/.env.local
// (например, если локально бэк висит на :8081 из-за занятого 8080).
// Без переопределения — стандарт :8080.
export default defineConfig(function (_a) {
    var mode = _a.mode;
    // Второй аргумент loadEnv — корень для поиска .env-файлов. "." = текущая
    // директория, vite сам резолвит относительно cwd. Не используем process.cwd()
    // чтобы не тянуть @types/node ради одной строки.
    var env = loadEnv(mode, '.', '');
    var apiTarget = env.VITE_API_TARGET || 'http://localhost:8080';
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
