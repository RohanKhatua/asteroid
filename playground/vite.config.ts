import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [react()],
  // The inspector worker is an ES module (it imports the Go wasm glue).
  worker: { format: 'es' },
  // React + CodeMirror is ~170 kB gzipped in one chunk; that's expected here.
  build: { chunkSizeWarningLimit: 600 },
});
