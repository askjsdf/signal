<script lang="ts">
	import { goto } from '$app/navigation';
	import { logout } from '$lib/api/login';
	import { t } from '$lib/i18n';
	import { Command, LogOut } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import Section from './Section.svelte';
	import {
		shortcuts,
		toggleShow as toggleShowShortcutHelpModal
	} from '$lib/components/ShortcutHelpModal.svelte';

	const version = import.meta.env.UTOO?.version || 'v1.0.0';

	async function handleLogout() {
		if (!confirm(t('auth.logout.confirm'))) {
			return;
		}

		try {
			await logout();
			await goto('/login');
		} catch {
			toast.error(t('auth.logout.failed_message'));
		}
	}
</script>

<Section id="account" title={t('settings.account')}>
	<div class="flex flex-col gap-4">
		<div class="flex items-center justify-between">
			<div>
				<p class="font-medium">{t('common.logout')}</p>
				<p class="text-base-content/60 text-sm">{t('settings.account.logout.description')}</p>
			</div>
			<button onclick={handleLogout} class="btn btn-error btn-sm">
				<LogOut class="size-4" />
				{t('common.logout')}
			</button>
		</div>

		<div class="divider my-0"></div>

		<div class="text-base-content/50 text-sm">
			{t('settings.account.version')}: {version}
		</div>
	</div>
</Section>
