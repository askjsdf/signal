<script lang="ts">
	import { Menu } from 'lucide-svelte';
	import type { Snippet } from 'svelte';
	import ActionSearch from './ActionSearch.svelte';

	interface Props {
		children?: Snippet;
		showSearch?: boolean;
		title?: string;
	}

	let { title, children, showSearch }: Props = $props();
</script>

<header class="bg-base-100 border-neutral sticky top-0 z-50 border-b py-2">
	<div class="flex flex-col justify-between px-1 md:px-4 lg:flex-row lg:items-center lg:px-8">
		<div class="flex w-full items-center justify-between gap-4 lg:w-auto">
			<label for="sidebar-toggle" class="btn btn-ghost btn-square lg:hidden">
				<Menu class="size-4" />
			</label>
			{#if showSearch}
				<ActionSearch />
			{:else if title}
				<span class="text-base-content/60 text-sm">{title}</span>
			{/if}
			<!-- Mobile: render children on same row as hamburger menu -->
			<div class="lg:hidden">
				{@render children?.()}
			</div>
		</div>
		<!-- Desktop: render children on the right side -->
		<div class="ml-auto hidden lg:block">
			{@render children?.()}
		</div>
	</div>
</header>
