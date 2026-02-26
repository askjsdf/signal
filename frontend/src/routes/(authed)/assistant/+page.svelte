<script lang="ts">
	import { getCurrentUser, type CurrentUser } from '$lib/api/login';
	import { getItem, listItems } from '$lib/api/item';
	import { sendChatMessage, createProgressStream } from '$lib/api/chat';
	import type { Item } from '$lib/api/model';
	import { getFavicon } from '$lib/api/favicon';
	import { openPreview } from '$lib/components/ItemPreviewModal.svelte';
	import PageNavHeader from '$lib/components/PageNavHeader.svelte';
	import { t } from '$lib/i18n';
	import { marked } from 'marked';
	import { Bot, Send, SendHorizontal, X, Newspaper } from 'lucide-svelte';
	import { onMount, tick } from 'svelte';

	// 配置 marked 选项
	marked.setOptions({
		breaks: true,
		gfm: true
	});

	function renderMarkdown(content: string): string {
		return marked.parse(content) as string;
	}

	let currentUser = $state<CurrentUser | null>(null);

	onMount(async () => {
		try {
			currentUser = await getCurrentUser();
		} catch (e) {
			console.error('Failed to load current user:', e);
		}
		// 加载情报列表
		await loadItems();
	});

	// 获取用户头像首字母
	function getUserInitial(): string {
		if (!currentUser) return 'U';
		return (currentUser.nickname || currentUser.username || 'U').charAt(0).toUpperCase();
	}

	// 情报列表相关
	let items = $state<Item[]>([]);
	let itemsLoading = $state(true);
	let unreadOnly = $state(false);
	let selectedItems = $state<Item[]>([]);

	async function loadItems() {
		itemsLoading = true;
		try {
			const result = await listItems({
				unread: unreadOnly ? true : undefined,
				page_size: 50
			});
			items = result.items;
		} catch (e) {
			console.error('Failed to load items:', e);
		} finally {
			itemsLoading = false;
		}
	}

	function toggleUnreadFilter() {
		unreadOnly = !unreadOnly;
		loadItems();
	}

	function isSelected(item: Item): boolean {
		return selectedItems.some((i) => i.id === item.id);
	}

	const MAX_SELECTED_ITEMS = 5;

	function addToSelection(e: MouseEvent, item: Item) {
		e.stopPropagation();
		if (!isSelected(item) && selectedItems.length < MAX_SELECTED_ITEMS) {
			selectedItems = [...selectedItems, item];
		}
	}

	function canAddMore(): boolean {
		return selectedItems.length < MAX_SELECTED_ITEMS;
	}

	function removeFromSelection(item: Item) {
		selectedItems = selectedItems.filter((i) => i.id !== item.id);
	}

	async function handleItemClick(item: Item, index: number) {
		const fullItem = await getItem(item.id);
		openPreview(fullItem, items, index, (i) => {
			if (items[i]?.unread) {
				items[i].unread = false;
			}
		});
		// 标记为已读
		if (items[index]?.unread) {
			items[index].unread = false;
		}
	}

	function timeDiff(d: Date) {
		const diff = new Date().getTime() - new Date(d).getTime();
		if (diff < 0) return '?';
		const hours = Math.floor(diff / (1000 * 60 * 60));
		const days = Math.floor(hours / 24);
		if (days > 0) return days + 'd';
		if (hours > 0) return hours + 'h';
		return 'now';
	}

	// 聊天相关
	type Message = {
		role: 'user' | 'assistant';
		content: string;
		timestamp: Date;
		references?: Item[];
	};

	let messages = $state<Message[]>([]);
	let inputValue = $state('');
	let isLoading = $state(false);
	let sessionId = $state<string | undefined>(undefined);
	let progressStatus = $state<string>('');
	let chatContainer: HTMLDivElement;
	let mobileDrawerOpen = $state(false);

	async function scrollToBottom() {
		await tick();
		if (chatContainer) {
			chatContainer.scrollTop = chatContainer.scrollHeight;
		}
	}

	// 打字机效果：逐字输出并实时渲染 Markdown
	let isTyping = $state(false);
	let typingMessageIndex = $state(-1);

	async function typewriterEffect(fullText: string, messageIndex: number) {
		isTyping = true;
		typingMessageIndex = messageIndex;

		const CHARS_PER_FRAME = 2; // 每帧字符数
		const FRAME_DELAY = 30;    // 帧延迟 ms

		let currentIndex = 0;

		return new Promise<void>((resolve) => {
			const typeNext = () => {
				if (currentIndex >= fullText.length) {
					// 完成，确保显示完整内容
					messages[messageIndex].content = fullText;
					isTyping = false;
					typingMessageIndex = -1;
					scrollToBottom();
					resolve();
					return;
				}

				// 增加字符
				currentIndex = Math.min(currentIndex + CHARS_PER_FRAME, fullText.length);

				// 智能截断：确保 Markdown 语法完整
				let displayText = fullText.slice(0, currentIndex);
				displayText = ensureCompleteMarkdown(displayText);

				messages[messageIndex].content = displayText;
				scrollToBottom();

				requestAnimationFrame(() => {
					setTimeout(typeNext, FRAME_DELAY);
				});
			};

			typeNext();
		});
	}

	// 确保 Markdown 语法完整，避免渲染错误
	function ensureCompleteMarkdown(text: string): string {
		let result = text;

		// 处理未闭合的粗体 **
		const boldCount = (result.match(/\*\*/g) || []).length;
		if (boldCount % 2 !== 0) {
			// 找到最后一个 ** 的位置，截断到它之前
			const lastBold = result.lastIndexOf('**');
			if (lastBold > 0) {
				result = result.slice(0, lastBold);
			}
		}

		// 处理未闭合的斜体 * (单个)
		const italicMatches = result.match(/(?<!\*)\*(?!\*)/g) || [];
		if (italicMatches.length % 2 !== 0) {
			const lastItalic = result.lastIndexOf('*');
			if (lastItalic > 0 && result[lastItalic - 1] !== '*' && (result[lastItalic + 1] !== '*' || lastItalic === result.length - 1)) {
				result = result.slice(0, lastItalic);
			}
		}

		// 处理未闭合的行内代码 `
		const codeCount = (result.match(/`/g) || []).length;
		if (codeCount % 2 !== 0) {
			const lastCode = result.lastIndexOf('`');
			if (lastCode > 0) {
				result = result.slice(0, lastCode);
			}
		}

		// 处理未闭合的代码块 ```
		const codeBlockCount = (result.match(/```/g) || []).length;
		if (codeBlockCount % 2 !== 0) {
			const lastCodeBlock = result.lastIndexOf('```');
			if (lastCodeBlock > 0) {
				result = result.slice(0, lastCodeBlock);
			}
		}

		return result;
	}

	function formatTime(date: Date): string {
		return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' });
	}

	async function sendMessage() {
		if (!inputValue.trim() || isLoading) return;

		const userMessage = inputValue.trim();
		const references = selectedItems.length > 0 ? [...selectedItems] : undefined;
		const referenceIds = selectedItems.map((item) => item.id);
		inputValue = '';
		selectedItems = [];

		messages = [...messages, { role: 'user', content: userMessage, timestamp: new Date(), references }];
		isLoading = true;
		progressStatus = '';
		scrollToBottom();

		// 生成新的 session_id 用于进度监听
		const newSessionId = sessionId || crypto.randomUUID();
		let closeProgressStream: (() => void) | null = null;

		try {
			// 建立 SSE 连接监听进度
			closeProgressStream = createProgressStream(
				newSessionId,
				(status) => {
					progressStatus = status;
				},
				(error) => {
					console.error('Progress stream error:', error);
				}
			);

			// 构建历史消息（最近 10 轮对话）
			const history = messages.slice(-20).map((m) => ({
				role: m.role,
				content: m.content
			}));

			// 调用后端 API
			const response = await sendChatMessage({
				session_id: newSessionId,
				message: userMessage,
				reference_ids: referenceIds,
				history
			});

			// 保存 session_id
			sessionId = response.session_id;

			// 添加 AI 回复（先添加空消息，然后打字机效果填充）
			const newMessageIndex = messages.length;
			messages = [
				...messages,
				{
					role: 'assistant',
					content: '',
					timestamp: new Date()
				}
			];
			scrollToBottom();

			// 打字机效果输出
			await typewriterEffect(response.reply, newMessageIndex);
		} catch (error) {
			console.error('Chat error:', error);
			// 显示错误信息
			messages = [
				...messages,
				{
					role: 'assistant',
					content: '抱歉，发生了错误，请稍后重试。',
					timestamp: new Date()
				}
			];
		} finally {
			// 关闭 SSE 连接
			closeProgressStream?.();
			isLoading = false;
			progressStatus = '';
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			sendMessage();
		}
	}
</script>

<svelte:head>
	<title>{t('common.ai_assistant')}</title>
</svelte:head>

<!-- 移动端显示导航栏 -->
<div class="lg:hidden">
	<PageNavHeader>
		<button
			onclick={() => (mobileDrawerOpen = true)}
			class="btn btn-ghost btn-square"
		>
			<Newspaper class="size-5" />
		</button>
	</PageNavHeader>
</div>

<!-- 双栏布局容器 -->
<div class="fixed inset-0 top-[49px] lg:top-0 lg:left-72 flex bg-base-100">
	<!-- 左侧：情报列表 -->
	<div class="w-80 shrink-0 border-r border-base-300 flex flex-col bg-base-100 hidden lg:flex">
		<!-- 列表头部 -->
		<div class="flex items-center justify-between px-4 py-3 border-b border-base-300">
			<h2 class="font-bold">情报列表</h2>
			<label class="label cursor-pointer gap-2">
				<span class="label-text text-xs">{t('common.unread_only')}</span>
				<input
					type="checkbox"
					class="toggle toggle-primary toggle-xs"
					checked={unreadOnly}
					onchange={toggleUnreadFilter}
				/>
			</label>
		</div>

		<!-- 情报列表 -->
		<div class="flex-1 overflow-y-auto">
			{#if itemsLoading}
				<div class="flex flex-col gap-1 p-2">
					{#each [1, 2, 3, 4, 5] as _}
						<div class="skeleton h-12 w-full rounded"></div>
					{/each}
				</div>
			{:else if items.length === 0}
				<div class="flex items-center justify-center h-32 text-base-content/50 text-sm">
					暂无情报
				</div>
			{:else}
				<ul class="menu menu-sm p-2 gap-1">
					{#each items as item, i}
						<li>
							<button
								onclick={() => handleItemClick(item, i)}
								class="group relative flex items-start gap-2 rounded-lg p-2 overflow-hidden {isSelected(item) ? 'bg-info/10' : 'hover:bg-info/10'}"
							>
								<!-- 未读指示器 -->
								<span
									class="mt-1.5 size-2 shrink-0 rounded-full {item.unread ? 'bg-primary' : 'bg-transparent'}"
								></span>

								<!-- 内容 -->
								<div class="flex-1 min-w-0 text-left">
									<h3 class="line-clamp-2 text-sm font-medium {!item.unread ? 'text-base-content/60' : ''}">
										{item.title || item.link}
									</h3>
									<div class="flex items-center gap-2 mt-1 text-xs text-base-content/50">
										<div class="avatar">
											<div class="size-3 rounded-full">
												<img src={getFavicon(item.feed.link)} alt={item.feed.name} loading="lazy" />
											</div>
										</div>
										<span class="line-clamp-1 flex-1">{item.feed.name}</span>
										<span class="shrink-0">{timeDiff(item.pub_date)}</span>
									</div>
								</div>

								<!-- 已引用标记 / 悬停遮罩层 -->
								{#if isSelected(item)}
									<span class="text-xs text-info shrink-0">已引用</span>
								{:else if canAddMore()}
									<!-- svelte-ignore a11y_click_events_have_key_events -->
									<!-- svelte-ignore a11y_no_static_element_interactions -->
									<div
										onclick={(e) => addToSelection(e, item)}
										class="absolute inset-y-0 right-0 w-10 bg-info flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer rounded-r-lg"
									>
										<SendHorizontal class="size-4 text-info-content" />
									</div>
								{/if}
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</div>

	<!-- 右侧：对话区域 -->
	<div class="flex-1 flex flex-col min-w-0">
		<!-- 聊天消息区域 -->
		<div bind:this={chatContainer} class="flex-1 overflow-y-auto p-4 lg:p-6">
			{#if messages.length === 0}
				<!-- 空状态 -->
				<div class="flex flex-col items-center justify-center h-full text-center">
					<div
						class="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mb-4"
					>
						<Bot class="w-8 h-8 text-primary" />
					</div>
					<h2 class="text-xl font-bold mb-2">{t('common.ai_assistant')}</h2>
					<p class="text-base-content/60 max-w-md text-sm">
						选择情报，向我提问进行深度分析
					</p>
				</div>
			{:else}
				<!-- 消息列表 -->
				<div class="max-w-4xl mx-auto space-y-4">
					{#each messages as message, msgIndex}
						<div class="chat {message.role === 'user' ? 'chat-end' : 'chat-start'}">
							<!-- 头像 -->
							<div class="chat-image avatar">
								<div class="w-8 rounded-full {message.role === 'user' ? 'bg-primary text-primary-content' : 'bg-base-300 text-base-content'}">
									{#if message.role === 'user'}
										{#if currentUser?.avatar}
											<img src={currentUser.avatar} alt="Avatar" />
										{:else}
											<div class="flex size-full items-center justify-center text-xs font-bold">
												{getUserInitial()}
											</div>
										{/if}
									{:else}
										<div class="flex size-full items-center justify-center">
											<Bot class="w-4 h-4" />
										</div>
									{/if}
								</div>
							</div>
							<!-- 消息头部 -->
							<div class="chat-header mb-1">
								<time class="text-xs opacity-50">{formatTime(message.timestamp)}</time>
							</div>
							<!-- 消息内容 -->
							<div
								class="chat-bubble {message.role === 'user'
									? 'bg-black text-white'
									: 'bg-base-200 text-base-content'} max-w-[85%]"
							>
								{#if message.role === 'assistant'}
									<div class="prose prose-sm max-w-none prose-p:my-2 prose-ul:my-2 prose-ol:my-2 prose-li:my-0.5 prose-headings:my-2">
										{@html renderMarkdown(message.content)}{#if isTyping && typingMessageIndex === msgIndex}<span class="inline-block w-0.5 h-4 bg-current animate-pulse ml-0.5 align-middle"></span>{/if}
									</div>
								{:else}
									<!-- 引用的情报胶囊 -->
									{#if message.references && message.references.length > 0}
										<div class="flex flex-wrap gap-1.5 mb-2">
											{#each message.references as ref, refIndex}
												<!-- svelte-ignore a11y_click_events_have_key_events -->
												<!-- svelte-ignore a11y_no_static_element_interactions -->
												<div
													onclick={async () => {
														const fullItem = await getItem(ref.id);
														openPreview(fullItem, message.references ?? [], refIndex);
													}}
													class="flex items-center gap-1 h-6 max-w-36 rounded-full bg-white/20 pl-1.5 pr-2 text-xs cursor-pointer hover:bg-white/30 transition-colors"
												>
													<div class="avatar">
														<div class="size-3.5 rounded-full">
															<img src={getFavicon(ref.feed.link)} alt={ref.feed.name} loading="lazy" />
														</div>
													</div>
													<span class="truncate">{ref.title}</span>
												</div>
											{/each}
										</div>
									{/if}
									<p class="whitespace-pre-wrap text-sm">{message.content}</p>
								{/if}
							</div>
						</div>
					{/each}
					{#if isLoading && !isTyping}
						<div class="chat chat-start">
							<div class="chat-image avatar">
								<div class="w-8 rounded-full bg-base-300 text-base-content">
									<div class="flex size-full items-center justify-center">
										<Bot class="w-4 h-4" />
									</div>
								</div>
							</div>
							<div class="chat-bubble bg-base-200 text-base-content">
								<div class="flex items-center gap-2">
									<span class="loading loading-spinner loading-xs"></span>
									<span class="text-sm">{progressStatus || '正在思考...'}</span>
								</div>
							</div>
						</div>
					{/if}
				</div>
			{/if}
		</div>

		<!-- 引用胶囊区域 -->
		{#if selectedItems.length > 0}
			<div class="flex gap-2 px-4 pb-3 overflow-x-auto border-t border-base-300 pt-3 bg-base-100 scrollbar-hide lg:justify-center">
				{#each selectedItems as item}
					<div
						class="flex items-center gap-1.5 h-7 shrink-0 max-w-40 rounded-full bg-info/20 pl-2 pr-1 text-xs"
					>
						<div class="avatar">
							<div class="size-4 rounded-full">
								<img src={getFavicon(item.feed.link)} alt={item.feed.name} loading="lazy" />
							</div>
						</div>
						<span class="truncate flex-1" title={item.title}>{item.title}</span>
						<button
							type="button"
							onclick={() => removeFromSelection(item)}
							class="btn btn-ghost btn-xs btn-circle size-5 shrink-0 opacity-50 hover:opacity-100"
						>
							<X class="size-3" />
						</button>
					</div>
				{/each}
			</div>
		{/if}

		<!-- 输入区域 -->
		<div class="{selectedItems.length > 0 ? '' : 'border-t border-base-300'} p-4 bg-base-100">
			<div class="max-w-4xl mx-auto">
				<form
					onsubmit={(e) => {
						e.preventDefault();
						sendMessage();
					}}
				>
					<div class="join w-full shadow-sm">
						<label class="input input-bordered join-item flex-1 focus-within:outline-none">
							<Send class="size-4 opacity-50" />
							<input
								type="text"
								bind:value={inputValue}
								onkeydown={handleKeydown}
								placeholder={selectedItems.length > 0 ? `分析已引用的 ${selectedItems.length} 条情报...` : '输入你的问题...'}
								class="w-full"
							/>
						</label>
						<button
							type="submit"
							disabled={!inputValue.trim() || isLoading}
							class="btn bg-black text-white hover:bg-black/80 join-item"
						>
							{#if isLoading}
								<span class="loading loading-spinner loading-xs"></span>
							{:else}
								<Send class="size-4" />
							{/if}
						</button>
					</div>
				</form>
			</div>
		</div>
	</div>
</div>

<!-- 移动端情报列表抽屉 -->
{#if mobileDrawerOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="fixed inset-0 z-50 lg:hidden">
		<!-- 背景遮罩 -->
		<div
			class="absolute inset-0 bg-black/50"
			onclick={() => (mobileDrawerOpen = false)}
		></div>
		<!-- 抽屉内容 -->
		<div class="absolute top-0 right-0 bottom-0 w-80 bg-base-100 shadow-xl flex flex-col animate-slide-in-right">
			<!-- 头部 -->
			<div class="flex items-center justify-between px-4 py-3 border-b border-base-300">
				<h2 class="font-bold">情报列表</h2>
				<div class="flex items-center gap-2">
					<label class="label cursor-pointer gap-2">
						<span class="label-text text-xs">{t('common.unread_only')}</span>
						<input
							type="checkbox"
							class="toggle toggle-primary toggle-xs"
							checked={unreadOnly}
							onchange={toggleUnreadFilter}
						/>
					</label>
					<button onclick={() => (mobileDrawerOpen = false)} class="btn btn-ghost btn-sm btn-square">
						<X class="size-4" />
					</button>
				</div>
			</div>
			<!-- 列表内容 -->
			<div class="flex-1 overflow-y-auto">
				{#if itemsLoading}
					<div class="flex flex-col gap-1 p-2">
						{#each [1, 2, 3, 4, 5] as _}
							<div class="skeleton h-12 w-full rounded"></div>
						{/each}
					</div>
				{:else if items.length === 0}
					<div class="flex items-center justify-center h-32 text-base-content/50 text-sm">
						暂无情报
					</div>
				{:else}
					<ul class="menu menu-sm p-2 gap-1">
						{#each items as item, i}
							<li>
								<button
									onclick={() => {
										// 移动端：点击直接引用（切换选中状态），不关闭抽屉以便多选
										if (isSelected(item)) {
											removeFromSelection(item);
										} else if (canAddMore()) {
											selectedItems = [...selectedItems, item];
										}
									}}
									class="flex items-start gap-2 rounded-lg p-2 {isSelected(item) ? 'bg-info/10' : ''}"
								>
									<!-- 未读指示器 -->
									<span
										class="mt-1.5 size-2 shrink-0 rounded-full {item.unread ? 'bg-primary' : 'bg-transparent'}"
									></span>
									<!-- 内容 -->
									<div class="flex-1 min-w-0 text-left">
										<h3 class="line-clamp-2 text-sm font-medium {!item.unread ? 'text-base-content/60' : ''}">
											{item.title || item.link}
										</h3>
										<div class="flex items-center gap-2 mt-1 text-xs text-base-content/50">
											<div class="avatar">
												<div class="size-3 rounded-full">
													<img src={getFavicon(item.feed.link)} alt={item.feed.name} loading="lazy" />
												</div>
											</div>
											<span class="line-clamp-1 flex-1">{item.feed.name}</span>
											<span class="shrink-0">{timeDiff(item.pub_date)}</span>
										</div>
									</div>
									<!-- 已引用标记 -->
									{#if isSelected(item)}
										<span class="badge badge-info badge-sm shrink-0">已引用</span>
									{:else if !canAddMore()}
										<span class="badge badge-ghost badge-sm shrink-0 opacity-50">已满</span>
									{/if}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		</div>
	</div>
{/if}

<style>
	@keyframes slide-in-right {
		from {
			transform: translateX(100%);
		}
		to {
			transform: translateX(0);
		}
	}
	.animate-slide-in-right {
		animation: slide-in-right 0.2s ease-out;
	}
	/* 隐藏滚动条但保持滚动功能 */
	.scrollbar-hide {
		-ms-overflow-style: none;
		scrollbar-width: none;
	}
	.scrollbar-hide::-webkit-scrollbar {
		display: none;
	}
</style>
