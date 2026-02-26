<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { getFavicon } from '$lib/api/favicon';
	import { getCurrentUser, logout, type CurrentUser } from '$lib/api/login';
	import type { Feed } from '$lib/api/model';
	import { t } from '$lib/i18n';
	import { globalState } from '$lib/state.svelte';
	import {
		BookmarkCheck,
		ChevronDown,
		ChevronRight,
		List,
		LogOut,
		MessageCircle,
		Settings,
		Sparkles,
		type Icon
	} from 'lucide-svelte';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { shortcut, shortcuts } from './ShortcutHelpModal.svelte';

	let openGroups = $state<Record<number, boolean>>({});
	let currentUser = $state<CurrentUser | null>(null);
	let showUserMenu = $state(false);

	onMount(async () => {
		await loadCurrentUser();
	});

	async function loadCurrentUser() {
		try {
			currentUser = await getCurrentUser();
		} catch (e) {
			console.error('Failed to load current user:', e);
		}
	}

	async function handleLogout() {
		if (!confirm(t('auth.logout.confirm'))) return;
		try {
			await logout();
			await goto('/login');
		} catch (e) {
			toast.error(t('auth.logout.failed_message'));
		}
	}

	let groupList = $derived.by(() => {
		const groupFeeds: { id: number; name: string; feeds: (Feed & { indexInList: number })[] }[] =
			[];
		let curIndexInList = 0;
		globalState.groups.forEach((group) => {
			groupFeeds.push({
				id: group.id,
				name: group.name,
				feeds: globalState.feeds
					.filter((feed) => feed.group.id === group.id)
					.sort((a, b) => a.name.localeCompare(b.name))
					.map((feed) => ({
						...feed,
						indexInList: curIndexInList++
					}))
			});
		});
		return groupFeeds;
	});
	const version = import.meta.env.UTOO?.version || 'v1.0.0';

	type SystemNavLink = {
		label: string;
		url: string;
		icon: typeof Icon;
		shortcut: string;
	};
	const systemLinks: SystemNavLink[] = [
		{ label: t('common.all'), url: '/', icon: List, shortcut: shortcuts.gotoAllItemsPage.keys },
		{
			label: t('common.bookmark'),
			url: '/bookmarks',
			icon: BookmarkCheck,
			shortcut: shortcuts.gotoBookmarksPage.keys
		}
	];

	function isHighlight(url: string): boolean {
		let chunks = page.url.pathname.split('/');
		while (chunks.length > 1) {
			if (chunks.join('/') === url) {
				return true;
			}
			chunks.pop();
		}
		return false;
	}

	let selectedFeedIndex = $state(-1);
	async function moveFeed(direction: 'prev' | 'next') {
		const feedList = globalState.feeds;

		if (feedList.length === 0) return;

		if (direction === 'prev') {
			selectedFeedIndex -= 1;
			if (selectedFeedIndex < 0) {
				selectedFeedIndex = feedList.length - 1;
			}
		} else {
			selectedFeedIndex += 1;
			selectedFeedIndex %= feedList.length;
		}

		const el = document.getElementById(`sidebar-feed-${selectedFeedIndex}`);
		if (el) {
			openGroups[parseInt(el.getAttribute('data-group-id') ?? '-1')] = true;
			el.focus();
			// focus twice because <details> element's opening delay blocks the focus when
			// we open a new group (<details>)
			setTimeout(() => {
				if (!el) return;
				el.focus();
			}, 30);
		}
	}
</script>

<div class="hidden">
	<button onclick={() => moveFeed('next')} use:shortcut={shortcuts.nextFeed.keys}
		>{shortcuts.nextFeed.desc}</button
	>
	<button onclick={() => moveFeed('prev')} use:shortcut={shortcuts.prevFeed.keys}
		>{shortcuts.prevFeed.desc}</button
	>
</div>

<div class="flex h-full flex-col justify-between">
	<div>
		<a href="/" class="block w-full px-4 py-4 text-center">
			<div class="text-5xl font-black tracking-widest">Signal</div>
			<div class="text-base-content/70 mt-1 text-[20px] font-medium">行业情报系统</div>
		</a>

		<ul class="menu mt-6 w-full gap-0.5 text-[15px] font-medium">
			<li>
				<a href="/daily-brief" class="py-2.5 {isHighlight('/daily-brief') ? 'menu-active' : ''}">
					<Sparkles class="size-[18px]" /><span>{t('common.daily_brief')}</span>
				</a>
			</li>
			<li>
				<a href="/assistant" class="py-2.5 {isHighlight('/assistant') ? 'menu-active' : ''}">
					<MessageCircle class="size-[18px]" /><span>{t('common.ai_assistant')}</span>
				</a>
			</li>
			{#each systemLinks as v}
				<li>
					<a href={v.url} use:shortcut={v.shortcut} class="py-2.5 {isHighlight(v.url) ? 'menu-active' : ''}">
						<v.icon class="size-[18px]" /><span>{v.label}</span>
					</a>
				</li>
			{/each}
			<li>
				<a href="/settings" use:shortcut={shortcuts.gotoSettingsPage.keys} class="py-2.5 {isHighlight('/settings') ? 'menu-active' : ''}">
					<Settings class="size-[18px]" /><span>{t('common.settings')}</span>
				</a>
			</li>
		</ul>

		<ul class="menu mt-4 w-full gap-1">
			<li class="menu-title text-sm">{t('common.feeds')}</li>
			{#each groupList as group}
				{@const isOpen = openGroups[group.id]}
				<li class="p-0">
					<div class="gap-0 p-0">
						<button
							class="btn btn-ghost btn-sm btn-square"
							onclick={(event) => {
								event.preventDefault();
								openGroups[group.id] = !isOpen;
							}}
						>
							{#if isOpen}
								<ChevronDown class="size-4" />
							{:else}
								<ChevronRight class="size-4" />
							{/if}
						</button>
						<a
							href="/groups/{group.id}"
							class="line-clamp-1 block h-full grow place-content-center text-left"
						>
							{group.name}
						</a>
					</div>
					<ul class:hidden={!isOpen}>
						{#each group.feeds as feed}
							{@const textColor = feed.suspended
								? 'text-neutral-content/60'
								: feed.failure
									? 'text-error'
									: ''}
							<li>
								<a
									id="sidebar-feed-{feed.indexInList}"
									data-group-id={group.id}
									href="/feeds/{feed.id}"
									class={`${isHighlight('/feeds/' + feed.id) ? 'menu-active' : ''} focus:ring-2`}
								>
									<div class="avatar">
										<div class="size-4 rounded-full">
											<img src={getFavicon(feed.link)} alt={feed.name} loading="lazy" />
										</div>
									</div>
									<span class={`line-clamp-1 grow ${textColor}`}>{feed.name}</span>
									{#if feed.unread_count > 0}
										<span class="text-base-content/60 text-xs">{feed.unread_count}</span>
									{/if}
								</a>
							</li>
						{/each}
					</ul>
				</li>
			{/each}
		</ul>
	</div>

	<!-- User Profile at bottom -->
	{#if currentUser}
		<div class="mt-8 border-t border-base-300 px-2 pt-4">
			<div class="dropdown dropdown-top w-full">
				<button
					tabindex="0"
					role="button"
					class="btn btn-ghost w-full justify-start gap-3"
					onclick={() => (showUserMenu = !showUserMenu)}
				>
					<div class="avatar">
						<div class="bg-base-300 size-8 rounded-full">
							{#if currentUser.avatar}
								<img src={currentUser.avatar} alt="Avatar" />
							{:else}
								<div class="flex size-full items-center justify-center text-sm font-bold uppercase">
									{(currentUser.nickname || currentUser.username || 'U').charAt(0)}
								</div>
							{/if}
						</div>
					</div>
					<span class="line-clamp-1 text-left text-sm">
						{currentUser.nickname || currentUser.username || t('profile.unnamed')}
					</span>
				</button>
				<ul tabindex="0" class="dropdown-content menu bg-base-200 rounded-box z-50 w-full p-2 shadow">
					<li>
						<button onclick={handleLogout} class="text-error">
							<LogOut class="size-4" />
							{t('common.logout')}
						</button>
					</li>
				</ul>
			</div>
		</div>
	{/if}
</div>
