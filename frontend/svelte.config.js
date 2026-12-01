import adapter from '@sveltejs/adapter-node';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

/** @type {import('@sveltejs/kit').Config} */
const config = {
	// Consult https://svelte.dev/docs/kit/integrations
	// for more information about preprocessors
	preprocess: vitePreprocess(),

	kit: {
		outDir: process.env.SVELTEKIT_OUT_DIR || '.svelte-kit',
		adapter: adapter(),
		serviceWorker: { register: false },
		version: { pollInterval: 60_000 },
		env: {
			dir: '../',
		},
	},
};

export default config;
