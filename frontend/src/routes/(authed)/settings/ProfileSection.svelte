<script lang="ts">
	import { getCurrentUser, updateProfile, type CurrentUser } from '$lib/api/login';
	import { t } from '$lib/i18n';
	import { toast } from 'svelte-sonner';
	import { Camera, Pencil } from 'lucide-svelte';
	import Section from './Section.svelte';
	import { onMount } from 'svelte';

	let user = $state<CurrentUser | null>(null);
	let editNickname = $state('');
	let editAvatar = $state('');
	let loading = $state(false);
	let showEditModal = $state(false);
	let fileInput: HTMLInputElement;
	let modalRef: HTMLDialogElement;

	onMount(async () => {
		await loadUser();
	});

	async function loadUser() {
		try {
			user = await getCurrentUser();
		} catch (e) {
			console.error('Failed to load user:', e);
		}
	}

	function openEditModal() {
		editNickname = user?.nickname || '';
		editAvatar = user?.avatar || '';
		showEditModal = true;
		modalRef?.showModal();
	}

	function closeEditModal() {
		showEditModal = false;
		modalRef?.close();
	}

	function handleFileSelect(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 500 * 1024) {
			toast.error(t('profile.avatar.too_large'));
			return;
		}

		if (!file.type.startsWith('image/')) {
			toast.error(t('profile.avatar.invalid_type'));
			return;
		}

		const reader = new FileReader();
		reader.onload = (e) => {
			const result = e.target?.result as string;
			resizeImage(result, 200, 200, (resized) => {
				editAvatar = resized;
			});
		};
		reader.readAsDataURL(file);
	}

	function resizeImage(
		dataUrl: string,
		maxWidth: number,
		maxHeight: number,
		callback: (result: string) => void
	) {
		const img = new Image();
		img.onload = () => {
			const canvas = document.createElement('canvas');
			let { width, height } = img;

			if (width > height) {
				if (width > maxWidth) {
					height = (height * maxWidth) / width;
					width = maxWidth;
				}
			} else {
				if (height > maxHeight) {
					width = (width * maxHeight) / height;
					height = maxHeight;
				}
			}

			canvas.width = width;
			canvas.height = height;
			const ctx = canvas.getContext('2d');
			ctx?.drawImage(img, 0, 0, width, height);
			callback(canvas.toDataURL('image/jpeg', 0.8));
		};
		img.src = dataUrl;
	}

	async function handleSave() {
		loading = true;
		try {
			await updateProfile({
				nickname: editNickname || undefined,
				avatar: editAvatar || undefined
			});
			toast.success(t('state.success'));
			await loadUser();
			closeEditModal();
		} catch (e) {
			toast.error((e as Error).message);
		} finally {
			loading = false;
		}
	}

	function handleRemoveAvatar() {
		editAvatar = '';
	}
</script>

<Section id="profile" title={t('profile.title')} description={t('profile.description')}>
	<div class="flex items-center gap-6">
		<!-- Display Avatar -->
		<div class="avatar">
			<div class="bg-base-300 size-16 rounded-full">
				{#if user?.avatar}
					<img src={user.avatar} alt="Avatar" />
				{:else}
					<div class="flex size-full items-center justify-center text-xl font-bold uppercase">
						{(user?.nickname || user?.username || 'U').charAt(0)}
					</div>
				{/if}
			</div>
		</div>

		<!-- Display Nickname -->
		<div class="flex-1">
			<p class="text-lg font-medium">
				{user?.nickname || user?.username || t('profile.unnamed')}
			</p>
			{#if user?.nickname && user?.username}
				<p class="text-base-content/60 text-sm">@{user.username}</p>
			{/if}
		</div>

		<!-- Edit Button -->
		<button onclick={openEditModal} class="btn btn-ghost btn-sm gap-2">
			<Pencil class="size-4" />
			{t('common.edit')}
		</button>
	</div>
</Section>

<!-- Edit Modal -->
<dialog bind:this={modalRef} class="modal" onclose={() => (showEditModal = false)}>
	<div class="modal-box">
		<h3 class="text-lg font-bold">{t('profile.edit_title')}</h3>
		<div class="mt-4 flex flex-col gap-6">
			<!-- Avatar Edit -->
			<div class="flex flex-col items-center gap-2">
				<div class="relative">
					<div class="avatar">
						<div class="bg-base-300 size-24 rounded-full">
							{#if editAvatar}
								<img src={editAvatar} alt="Avatar" />
							{:else}
								<div class="flex size-full items-center justify-center text-3xl font-bold uppercase">
									{(editNickname || user?.username || 'U').charAt(0)}
								</div>
							{/if}
						</div>
					</div>
					<button
						onclick={() => fileInput.click()}
						class="btn btn-circle btn-sm btn-primary absolute bottom-0 right-0"
					>
						<Camera class="size-4" />
					</button>
					<input
						bind:this={fileInput}
						type="file"
						accept="image/*"
						class="hidden"
						onchange={handleFileSelect}
					/>
				</div>
				{#if editAvatar}
					<button onclick={handleRemoveAvatar} class="btn btn-ghost btn-xs text-error">
						{t('profile.avatar.remove')}
					</button>
				{/if}
			</div>

			<!-- Nickname Edit -->
			<div>
				<label class="label" for="edit-nickname">
					<span class="label-text font-medium">{t('profile.nickname')}</span>
				</label>
				<input
					id="edit-nickname"
					type="text"
					class="input input-bordered w-full"
					placeholder={user?.username || ''}
					bind:value={editNickname}
				/>
				<p class="text-base-content/60 mt-1 text-xs">{t('profile.nickname.hint')}</p>
			</div>
		</div>

		<div class="modal-action">
			<button onclick={closeEditModal} class="btn btn-ghost">{t('common.cancel')}</button>
			<button onclick={handleSave} class="btn btn-primary" disabled={loading}>
				{#if loading}
					<span class="loading loading-spinner loading-xs"></span>
				{/if}
				{t('common.save')}
			</button>
		</div>
	</div>
	<form method="dialog" class="modal-backdrop">
		<button>close</button>
	</form>
</dialog>
