<script lang="ts">
	import PageNavHeader from '$lib/components/PageNavHeader.svelte';
	import { t } from '$lib/i18n';
	import { Sparkles, Calendar, FileText } from 'lucide-svelte';

	let { data } = $props();

	function formatDate(dateStr: string): string {
		const date = new Date(dateStr);
		return date.toLocaleDateString('zh-CN', {
			year: 'numeric',
			month: 'long',
			day: 'numeric'
		});
	}
</script>

<svelte:head>
	<title>{t('common.daily_brief')}</title>
</svelte:head>

<PageNavHeader />

<div class="px-4 lg:px-8">
	<div class="py-6">
		<h1 class="text-3xl font-bold flex items-center gap-3">
			<Sparkles class="size-8 text-primary" />
			{t('common.daily_brief')}
		</h1>
	</div>

	{#await data.briefs}
		<div class="flex justify-center py-20">
			<span class="loading loading-spinner loading-lg"></span>
		</div>
	{:then response}
		{#if response.briefs.length === 0}
			<div class="flex flex-col items-center justify-center py-20">
				<div class="text-base-content/30 mb-6">
					<FileText class="size-16" />
				</div>
				<p class="text-base-content/60">{t('state.no_data')}</p>
			</div>
		{:else}
			<div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
				{#each response.briefs as brief (brief.id)}
					<a
						href="/daily-brief/{brief.date}"
						class="card bg-base-100 shadow-md hover:shadow-lg transition-shadow border border-base-200 overflow-hidden group"
					>
						{#if brief.cover_image}
							<figure class="h-40 overflow-hidden">
								<img
									src={brief.cover_image}
									alt={brief.title}
									class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
									loading="lazy"
									onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }}
								/>
							</figure>
						{/if}
						<div class="card-body p-4">
							<div class="flex items-center gap-2 text-sm text-base-content/60 mb-2">
								<Calendar class="size-4" />
								<span>{formatDate(brief.date)}</span>
								<span class="badge badge-primary badge-sm ml-auto">{brief.intel_count} 条情报</span>
							</div>
							<h2 class="card-title text-lg line-clamp-2">{brief.title}</h2>
							<p class="text-base-content/70 text-sm line-clamp-3">{brief.summary}</p>
							{#if brief.tags && brief.tags.length > 0}
								<div class="flex flex-wrap gap-1 mt-2">
									{#each brief.tags.slice(0, 4) as tag}
										<span class="badge badge-outline badge-sm">{tag}</span>
									{/each}
								</div>
							{/if}
							{#if brief.key_metric}
								<div class="mt-2 text-xs text-primary font-medium">
									{brief.key_metric}
								</div>
							{/if}
						</div>
					</a>
				{/each}
			</div>
		{/if}
	{:catch error}
		<div class="alert alert-error">
			<span>{error.message}</span>
		</div>
	{/await}
</div>
