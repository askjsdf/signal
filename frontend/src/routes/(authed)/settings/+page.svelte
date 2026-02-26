<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import PageNavHeader from '$lib/components/PageNavHeader.svelte';
	import { onMount } from 'svelte';
	import GlobalActionSection from './GlobalActionSection.svelte';
	import GroupSection from './GroupSection.svelte';
	import AppearanceSection from './AppearanceSection.svelte';
	import AccountSection from './AccountSection.svelte';
	import UserSection from './UserSection.svelte';
	import ProfileSection from './ProfileSection.svelte';
	import { t } from '$lib/i18n';
	import { getCurrentUser } from '$lib/api/login';

	let isAdmin = $state(false);

	const baseLinks: {
		label: string;
		hash: string;
	}[] = [
		{ label: t('profile.title'), hash: '#profile' },
		{ label: t('settings.global_actions'), hash: '#global-actions' },
		{ label: t('settings.appearance'), hash: '#appearance' },
		{ label: t('common.groups'), hash: '#groups' },
		{ label: t('settings.account'), hash: '#account' }
	];

	const links = $derived(
		isAdmin
			? [{ label: t('admin.users.title'), hash: '#users' }, ...baseLinks]
			: baseLinks
	);

	onMount(async () => {
		try {
			const currentUser = await getCurrentUser();
			isAdmin = currentUser.is_admin;
		} catch (e) {
			console.error('Failed to get current user:', e);
		}

		const url = page.url;
		if (!links.map((v) => v.hash).includes(url.hash)) {
			url.hash = links[0].hash;
			goto(url);
		}
	});
</script>

<svelte:head>
	<title>{t('common.settings')}</title>
</svelte:head>

<div class="flex flex-col">
	<PageNavHeader></PageNavHeader>
	<div class="px-4 lg:px-8">
		<div class="py-6">
			<h1 class="text-3xl font-bold">{t('common.settings')}</h1>
		</div>
		<div class="relative flex flex-col gap-6 lg:flex-row lg:gap-14">
			<!-- 导航栏仅在大屏幕显示 -->
			<div class="hidden lg:block lg:w-52">
				<ul class="menu rounded-box sticky top-10 w-full">
					{#each links as link}
						<li>
							<a href={link.hash} class={`${page.url.hash === link.hash ? 'font-semibold' : ''}`}>
								{link.label}
							</a>
						</li>
					{/each}
				</ul>
			</div>
			<div class="flex grow flex-col gap-6">
				<UserSection />
				<ProfileSection />
				<GlobalActionSection />
				<AppearanceSection />
				<GroupSection />
				<AccountSection />
			</div>
		</div>
	</div>
</div>
