<script lang="ts">
	import PageNavHeader from '$lib/components/PageNavHeader.svelte';
	import { t } from '$lib/i18n';

	let { data } = $props();
</script>

<svelte:head>
	{#await data.brief then brief}
		<title>{brief.title} - {t('common.daily_brief')}</title>
	{/await}
</svelte:head>

<!-- 移动端显示导航栏 -->
<div class="lg:hidden">
	<PageNavHeader title={t('common.daily_brief')} />
</div>

<!-- iframe 容器：移动端顶部留出导航栏空间，桌面端全屏 -->
<div class="fixed inset-0 top-[49px] lg:top-0 lg:left-72">
	{#await data.brief}
		<div class="flex justify-center items-center h-full">
			<span class="loading loading-spinner loading-lg"></span>
		</div>
	{:then brief}
		<iframe
			src="/api/daily-briefs/{brief.date}/html"
			title={brief.title}
			class="w-full h-full border-0"
		></iframe>
	{:catch error}
		<div class="flex flex-col items-center justify-center h-full">
			<div class="alert alert-error max-w-md">
				<span>加载失败: {error.message}</span>
			</div>
			<a href="/daily-brief" class="btn btn-primary mt-4">返回列表</a>
		</div>
	{/await}
</div>
