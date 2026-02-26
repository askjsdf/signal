/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';

const sw = self as unknown as ServiceWorkerGlobalScope;

const CACHE_NAME = `cache-${version}`;

// 需要缓存的静态资源
const ASSETS = [
	...build, // 构建产物（JS/CSS）
	...files  // 静态文件（图标等）
];

// 安装时缓存静态资源
sw.addEventListener('install', (event) => {
	event.waitUntil(
		caches.open(CACHE_NAME).then((cache) => cache.addAll(ASSETS)).then(() => {
			sw.skipWaiting();
		})
	);
});

// 激活时清理旧缓存
sw.addEventListener('activate', (event) => {
	event.waitUntil(
		caches.keys().then((keys) => {
			return Promise.all(
				keys.filter((key) => key !== CACHE_NAME).map((key) => caches.delete(key))
			);
		}).then(() => {
			sw.clients.claim();
		})
	);
});

// 请求拦截策略
sw.addEventListener('fetch', (event) => {
	const url = new URL(event.request.url);

	// 只处理同源请求
	if (url.origin !== location.origin) return;

	// API 请求使用 Network First 策略
	if (url.pathname.startsWith('/api')) {
		event.respondWith(
			fetch(event.request).catch(() => {
				return caches.match(event.request) as Promise<Response>;
			})
		);
		return;
	}

	// 静态资源使用 Cache First 策略
	if (ASSETS.includes(url.pathname)) {
		event.respondWith(
			caches.match(event.request).then((cached) => {
				return cached || fetch(event.request);
			})
		);
		return;
	}

	// 页面导航使用 Network First，失败时返回缓存的首页
	if (event.request.mode === 'navigate') {
		event.respondWith(
			fetch(event.request).catch(() => {
				return caches.match('/') as Promise<Response>;
			})
		);
		return;
	}
});
