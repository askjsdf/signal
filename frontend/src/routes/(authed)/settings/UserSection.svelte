<script lang="ts">
	import { listUsers, createUser, updateUser, deleteUser, type User } from '$lib/api/user';
	import { getCurrentUser } from '$lib/api/login';
	import { toast } from 'svelte-sonner';
	import Section from './Section.svelte';
	import { t } from '$lib/i18n';
	import { onMount } from 'svelte';

	let users = $state<User[]>([]);
	let currentUserId = $state<number>(0);
	let isAdmin = $state(false);
	let loading = $state(true);

	// New user form
	let newUsername = $state('');
	let newPassword = $state('');
	let newIsAdmin = $state(false);
	let newWorkflowId = $state('');

	// Edit user state
	let editingUserId = $state<number | null>(null);
	let editUsername = $state('');
	let editPassword = $state('');
	let editIsAdmin = $state(false);
	let editWorkflowId = $state('');

	onMount(async () => {
		try {
			const currentUser = await getCurrentUser();
			currentUserId = currentUser.user_id;
			isAdmin = currentUser.is_admin;
			if (isAdmin) {
				await loadUsers();
			}
		} catch (e) {
			console.error('Failed to get current user:', e);
		}
		loading = false;
	});

	async function loadUsers() {
		try {
			users = await listUsers();
		} catch (e) {
			toast.error((e as Error).message);
		}
	}

	async function handleAddUser() {
		if (!newUsername || !newPassword) {
			toast.error(t('admin.users.error.required_fields'));
			return;
		}
		try {
			await createUser({
				username: newUsername,
				password: newPassword,
				is_admin: newIsAdmin,
				workflow_id: newWorkflowId || undefined
			});
			toast.success(t('state.success'));
			newUsername = '';
			newPassword = '';
			newIsAdmin = false;
			newWorkflowId = '';
			await loadUsers();
		} catch (e) {
			toast.error((e as Error).message);
		}
	}

	function startEdit(user: User) {
		editingUserId = user.id;
		editUsername = user.username;
		editPassword = '';
		editIsAdmin = user.is_admin;
		editWorkflowId = user.workflow_id || '';
	}

	function cancelEdit() {
		editingUserId = null;
	}

	async function handleUpdateUser() {
		if (editingUserId === null) return;
		try {
			const data: { username?: string; password?: string; is_admin?: boolean; workflow_id?: string } = {};
			if (editUsername) data.username = editUsername;
			if (editPassword) data.password = editPassword;
			data.is_admin = editIsAdmin;
			data.workflow_id = editWorkflowId || undefined;

			await updateUser(editingUserId, data);
			toast.success(t('state.success'));
			editingUserId = null;
			await loadUsers();
		} catch (e) {
			toast.error((e as Error).message);
		}
	}

	async function handleDeleteUser(id: number) {
		if (id === currentUserId) {
			toast.error(t('admin.users.error.delete_self'));
			return;
		}
		if (!confirm(t('admin.users.delete.confirm'))) return;
		try {
			await deleteUser(id);
			toast.success(t('state.success'));
			await loadUsers();
		} catch (e) {
			toast.error((e as Error).message);
		}
	}
</script>

{#if loading}
	<Section id="users" title={t('admin.users.title')} description={t('admin.users.description')}>
		<div class="flex justify-center py-4">
			<span class="loading loading-spinner loading-md"></span>
		</div>
	</Section>
{:else if isAdmin}
	<Section id="users" title={t('admin.users.title')} description={t('admin.users.description')}>
		<div class="flex flex-col space-y-4">
			<!-- Existing users -->
			{#each users as user}
				<div class="border-base-300 rounded-lg border p-3">
					{#if editingUserId === user.id}
						<!-- Edit mode -->
						<div class="flex flex-col gap-2">
							<div class="flex flex-wrap items-center gap-2">
								<input
									type="text"
									class="input input-sm w-full md:w-40"
									placeholder={t('common.username')}
									bind:value={editUsername}
								/>
								<input
									type="password"
									class="input input-sm w-full md:w-40"
									placeholder={t('admin.users.new_password')}
									bind:value={editPassword}
								/>
								<input
									type="text"
									class="input input-sm w-full md:w-48"
									placeholder={t('admin.users.workflow_id')}
									bind:value={editWorkflowId}
								/>
							</div>
							<div class="flex items-center gap-4">
								<label class="label cursor-pointer gap-2">
									<input
										type="checkbox"
										class="checkbox checkbox-sm"
										bind:checked={editIsAdmin}
										disabled={user.id === currentUserId}
									/>
									<span class="label-text">{t('admin.users.is_admin')}</span>
								</label>
								<div class="flex gap-2">
									<button onclick={handleUpdateUser} class="btn btn-sm btn-primary">
										{t('common.save')}
									</button>
									<button onclick={cancelEdit} class="btn btn-sm btn-ghost">
										{t('common.cancel')}
									</button>
								</div>
							</div>
						</div>
					{:else}
						<!-- View mode -->
						<div class="flex flex-wrap items-center justify-between gap-2">
							<div class="flex items-center gap-3">
								<span class="font-medium">{user.username}</span>
								{#if user.is_admin}
									<span class="badge badge-primary badge-sm">{t('admin.users.admin')}</span>
								{/if}
								{#if user.workflow_id}
									<span class="text-base-content/60 text-xs">
										{t('admin.users.workflow')}: {user.workflow_id}
									</span>
								{/if}
							</div>
							<div class="flex gap-2">
								<button onclick={() => startEdit(user)} class="btn btn-sm btn-ghost">
									{t('common.edit')}
								</button>
								<button
									onclick={() => handleDeleteUser(user.id)}
									class="btn btn-sm btn-ghost text-error"
									disabled={user.id === currentUserId}
								>
									{t('common.delete')}
								</button>
							</div>
						</div>
					{/if}
				</div>
			{/each}

			<!-- Add new user form -->
			<div class="border-base-300 rounded-lg border border-dashed p-3">
				<h3 class="mb-2 text-sm font-medium">{t('admin.users.add_new')}</h3>
				<div class="flex flex-col gap-2">
					<div class="flex flex-wrap items-center gap-2">
						<input
							type="text"
							class="input input-sm w-full md:w-40"
							placeholder={t('common.username')}
							bind:value={newUsername}
						/>
						<input
							type="password"
							class="input input-sm w-full md:w-40"
							placeholder={t('common.password')}
							bind:value={newPassword}
						/>
						<input
							type="text"
							class="input input-sm w-full md:w-48"
							placeholder={t('admin.users.workflow_id')}
							bind:value={newWorkflowId}
						/>
					</div>
					<div class="flex items-center gap-4">
						<label class="label cursor-pointer gap-2">
							<input type="checkbox" class="checkbox checkbox-sm" bind:checked={newIsAdmin} />
							<span class="label-text">{t('admin.users.is_admin')}</span>
						</label>
						<button onclick={handleAddUser} class="btn btn-sm btn-primary">
							{t('common.add')}
						</button>
					</div>
				</div>
			</div>
		</div>
	</Section>
{/if}
