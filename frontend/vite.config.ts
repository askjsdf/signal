import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import * as process from 'process';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [tailwindcss(), sveltekit()],
	define: {
		'import.meta.env.UTOO': JSON.stringify({
			version: process.env.VITE_UTOO_VERSION || 'v1.0.0'
		})
	},
	server: {
		port: 5175,
		proxy: {
			'/api': {
				target: 'http://localhost:8085',
				changeOrigin: true
			}
		}
	}
});
