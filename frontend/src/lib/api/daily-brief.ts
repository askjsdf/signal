import { api } from './api';

export type DailyBriefCard = {
	id: number;
	date: string;
	title: string;
	summary: string;
	cover_image: string | null;
	tags: string[];
	intel_count: number;
	key_metric: string;
};

export type DailyBriefListResponse = {
	briefs: DailyBriefCard[];
	total: number;
};

export type DailyBrief = DailyBriefCard & {
	html_content: string;
	item_count: number;
	created_at: string;
	updated_at: string;
};

export async function listDailyBriefs(limit = 20, offset = 0): Promise<DailyBriefListResponse> {
	return api.get('daily-briefs', { searchParams: { limit, offset } }).json();
}

export async function getDailyBriefByDate(date: string): Promise<DailyBrief> {
	return api.get(`daily-briefs/${date}`).json();
}

export async function getDailyBriefHTMLByDate(date: string): Promise<string> {
	return api.get(`daily-briefs/${date}/html`).text();
}
