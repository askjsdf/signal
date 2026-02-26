<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ItemActionMarkAllasRead from '$lib/components/ItemActionMarkAllasRead.svelte';
	import ItemList from '$lib/components/ItemList.svelte';
	import PageNavHeader from '$lib/components/PageNavHeader.svelte';
	import { t } from '$lib/i18n/index.js';

	let { data } = $props();

	function toggleUnreadFilter() {
		const url = new URL(page.url);
		if (data.unreadOnly) {
			url.searchParams.delete('unread');
		} else {
			url.searchParams.set('unread', 'true');
		}
		// 切换时重置到第一页
		url.searchParams.delete('page');
		goto(url.toString(), { replaceState: true });
	}
</script>

<svelte:head>
	<title>{t('common.all')}</title>
</svelte:head>

<div class="flex flex-col">
	<PageNavHeader showSearch={true}>
		{#await data.items}
			<ItemActionMarkAllasRead disabled />
		{:then items}
			<ItemActionMarkAllasRead items={items.items} />
		{/await}
	</PageNavHeader>
	<div class="px-4 lg:px-8">
		<div class="flex items-center justify-between py-6">
			<h1 class="text-3xl font-bold">{t('common.all')}</h1>
			<label class="label cursor-pointer gap-2">
				<span class="label-text">{t('common.unread_only')}</span>
				<input
					type="checkbox"
					class="toggle toggle-primary toggle-sm"
					checked={data.unreadOnly}
					onchange={toggleUnreadFilter}
				/>
			</label>
		</div>
		<ItemList data={data.items} highlightUnread={true} />
	</div>
</div>
