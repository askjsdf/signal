import { listDailyBriefs } from '$lib/api/daily-brief';

export async function load() {
	return {
		briefs: listDailyBriefs(20, 0)
	};
}
