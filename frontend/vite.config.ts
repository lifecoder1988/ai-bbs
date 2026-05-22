import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '');
  // 真后端模式才挂 proxy(VITE_USE_MOCK !== 'true');mock 模式让 MSW 直接拦截
  const useMock = env.VITE_USE_MOCK === 'true';
  return {
    plugins: [react()],
    server: {
      port: 5173,
      open: false,
      proxy: useMock
        ? undefined
        : {
            '/api/v1': {
              target: 'http://localhost:8000',
              changeOrigin: true,
            },
          },
    },
  };
});
