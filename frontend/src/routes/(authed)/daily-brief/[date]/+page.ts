import { getDailyBriefByDate } from '$lib/api/daily-brief';

export const prerender = false;

export async function load({ params }) {
	return {
		date: params.date,
		brief: getDailyBriefByDate(params.date)
	};
}
