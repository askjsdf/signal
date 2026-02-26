import { listItems, parseURLtoFilter } from '$lib/api/item';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url, depends }) => {
	depends('app:page');

	// 从 URL 参数读取 unread 状态，默认不过滤（显示全部）
	const unreadParam = url.searchParams.get('unread');
	const unreadOnly = unreadParam === 'true';

	const filter = parseURLtoFilter(url.searchParams, {
		unread: unreadOnly ? true : undefined,
		bookmark: undefined,
		feed_id: undefined
	});
	return {
		items: listItems(filter),
		unreadOnly
	};
};
