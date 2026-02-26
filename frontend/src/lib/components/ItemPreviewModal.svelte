<script module>
	import type { Item } from '$lib/api/model';
	import { updateUnread } from '$lib/api/item';

	let show = $state(false);
	let currentItem = $state<Item | null>(null);
	let itemsList = $state<Item[]>([]);
	let currentIndex = $state(-1);
	let onMarkRead: ((index: number) => void) | null = null;

	export function openPreview(
		item: Item,
		items: Item[],
		index: number,
		markReadCallback?: (index: number) => void
	) {
		currentItem = item;
		itemsList = items;
		currentIndex = index;
		onMarkRead = markReadCallback || null;
		show = true;

		// Mark as read when opening preview (API call)
		if (item.unread) {
			updateUnread([item.id], false);
			item.unread = false;
		}
	}

	export function closePreview() {
		show = false;
		currentItem = null;
	}
</script>

<script lang="ts">
	import { goto } from '$app/navigation';
	import { getItem } from '$lib/api/item';
	import { getFavicon } from '$lib/api/favicon';
	import { t } from '$lib/i18n';
	import { render } from '$lib/render-item';
	import {
		X,
		ChevronLeft,
		ChevronRight,
		ExternalLink,
		BookmarkCheck,
		Bookmark,
		Mail,
		MailOpen
	} from 'lucide-svelte';

	let modal = $state<HTMLDialogElement>();
	let loading = $state(false);

	$effect(() => {
		if (show && modal) {
			modal.showModal();
		}
	});

	let safeContent = $derived(
		currentItem ? render(currentItem.content, currentItem.link) : ''
	);

	async function navigateTo(direction: 'prev' | 'next') {
		if (!itemsList.length) return;

		let newIndex = currentIndex;
		if (direction === 'prev') {
			newIndex = currentIndex > 0 ? currentIndex - 1 : itemsList.length - 1;
		} else {
			newIndex = currentIndex < itemsList.length - 1 ? currentIndex + 1 : 0;
		}

		loading = true;
		try {
			// Get full item data
			const fullItem = await getItem(itemsList[newIndex].id);
			currentItem = fullItem;
			currentIndex = newIndex;

			// Mark as read
			if (fullItem.unread) {
				await updateUnread([fullItem.id], false);
				currentItem.unread = false;
				// Notify list to update UI
				onMarkRead?.(newIndex);
			}
		} finally {
			loading = false;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (!show) return;

		switch (e.key) {
			case 'Escape':
				closePreview();
				modal?.close();
				break;
			case 'ArrowLeft':
			case 'p':
				e.preventDefault();
				navigateTo('prev');
				break;
			case 'ArrowRight':
			case 'n':
				e.preventDefault();
				navigateTo('next');
				break;
			case 'Enter':
				if (currentItem) {
					modal?.close();
					goto('/items/' + currentItem.id);
				}
				break;
			case 'o':
				if (currentItem) {
					window.open(currentItem.link, '_blank');
				}
				break;
		}
	}

	function goToDetail() {
		if (currentItem) {
			modal?.close();
			goto('/items/' + currentItem.id);
		}
	}

	function toggleBookmark() {
		if (!currentItem) return;
		import('$lib/api/item').then(({ updateBookmark }) => {
			updateBookmark(currentItem!.id, !currentItem!.bookmark);
			currentItem!.bookmark = !currentItem!.bookmark;
			if (currentIndex >= 0 && itemsList[currentIndex]) {
				itemsList[currentIndex].bookmark = currentItem!.bookmark;
			}
		});
	}

	function toggleUnread() {
		if (!currentItem) return;
		updateUnread([currentItem.id], !currentItem.unread);
		currentItem.unread = !currentItem.unread;
		if (currentIndex >= 0 && itemsList[currentIndex]) {
			itemsList[currentIndex].unread = currentItem.unread;
		}
	}

	function openOriginal() {
		if (currentItem) {
			window.open(currentItem.link, '_blank');
		}
	}
</script>

<svelte:window on:keydown={handleKeydown} />

<dialog
	bind:this={modal}
	onclose={() => (show = false)}
	class="modal modal-bottom sm:modal-middle"
>
	<div class="modal-box flex h-[85vh] max-h-[85vh] w-full flex-col p-0 sm:h-[80vh]" style="max-width: 900px;">
		{#if currentItem}
			<!-- Header -->
			<div class="border-base-300 flex items-center justify-between border-b px-4 py-3">
				<div class="flex items-center gap-2">
					<button
						onclick={() => navigateTo('prev')}
						class="btn btn-ghost btn-sm btn-square"
						title={t('item.preview.prev')}
						disabled={loading}
					>
						<ChevronLeft class="size-5" />
					</button>
					<span class="text-base-content/60 text-sm">
						{currentIndex + 1} / {itemsList.length}
					</span>
					<button
						onclick={() => navigateTo('next')}
						class="btn btn-ghost btn-sm btn-square"
						title={t('item.preview.next')}
						disabled={loading}
					>
						<ChevronRight class="size-5" />
					</button>
				</div>
				<button onclick={() => modal?.close()} class="btn btn-ghost btn-sm btn-square">
					<X class="size-5" />
				</button>
			</div>

			<!-- Content -->
			<div class="flex-1 overflow-y-auto px-8 py-6">
				{#if loading}
					<div class="flex h-full items-center justify-center">
						<span class="loading loading-spinner loading-lg"></span>
					</div>
				{:else}
					<article class="w-full">
						<!-- Title -->
						<h1 class="text-2xl font-bold leading-tight sm:text-3xl">
							<a
								href={currentItem.link}
								target="_blank"
								class="inline-flex items-start gap-2 no-underline hover:underline"
							>
								<span>{currentItem.title || currentItem.link}</span>
								<ExternalLink class="mt-1 hidden size-4 shrink-0 sm:block" />
							</a>
						</h1>

						<!-- Meta -->
						<div class="mt-3 flex items-center gap-2 text-sm">
							<div class="avatar">
								<div class="size-4 rounded-full">
									<img
										src={getFavicon(currentItem.feed.link)}
										alt={currentItem.feed.name}
									/>
								</div>
							</div>
							<a
								href={'/feeds/' + currentItem.feed.id}
								onclick={() => modal?.close()}
								class="text-base-content/70 hover:underline"
							>
								{currentItem.feed.name}
							</a>
							<span class="text-base-content/50">•</span>
							<span class="text-base-content/50">
								{new Date(currentItem.pub_date).toLocaleString()}
							</span>
						</div>

						<!-- Article content -->
						<div class="prose prose-img:max-w-full mt-6 max-w-none">
							{@html safeContent}
						</div>
					</article>
				{/if}
			</div>

			<!-- Footer actions -->
			<div class="border-base-300 flex flex-wrap items-center justify-center gap-1 border-t px-4 py-3">
				<button
					onclick={toggleUnread}
					class="btn btn-ghost btn-sm"
					title={currentItem.unread ? t('item.mark_as_read') : t('item.mark_as_unread')}
				>
					{#if currentItem.unread}
						<Mail class="size-4" />
					{:else}
						<MailOpen class="size-4" />
					{/if}
					<span class="hidden sm:inline">
						{currentItem.unread ? t('item.mark_as_read') : t('item.mark_as_unread')}
					</span>
				</button>
				<button
					onclick={toggleBookmark}
					class="btn btn-ghost btn-sm"
					title={currentItem.bookmark
						? t('item.remove_from_bookmark')
						: t('item.add_to_bookmark')}
				>
					{#if currentItem.bookmark}
						<BookmarkCheck class="size-4 text-primary" />
					{:else}
						<Bookmark class="size-4" />
					{/if}
					<span class="hidden sm:inline">
						{currentItem.bookmark
							? t('item.remove_from_bookmark')
							: t('item.add_to_bookmark')}
					</span>
				</button>
				<button onclick={openOriginal} class="btn btn-ghost btn-sm" title={t('item.visit_the_original')}>
					<ExternalLink class="size-4" />
					<span class="hidden sm:inline">{t('item.visit_the_original')}</span>
				</button>
				<button onclick={goToDetail} class="btn btn-ghost btn-sm" title={t('item.preview.view_detail')}>
					{t('item.preview.view_detail')}
					<ChevronRight class="size-4" />
				</button>
			</div>
		{/if}
	</div>
	<form method="dialog" class="modal-backdrop">
		<button>close</button>
	</form>
</dialog>
