import { api } from './api';

export interface ChatMessage {
	role: 'user' | 'assistant';
	content: string;
}

export interface ChatRequest {
	session_id?: string;
	message: string;
	reference_ids: number[];
	history: ChatMessage[];
}

export interface ChatResponse {
	session_id: string;
	reply: string;
}

export interface ProgressEvent {
	session_id: string;
	status: string;
	timestamp: number;
}

export async function sendChatMessage(request: ChatRequest): Promise<ChatResponse> {
	return api
		.post('chat', {
			json: request,
			timeout: 120000 // 2 minutes timeout for AI response
		})
		.json<ChatResponse>();
}

export function createProgressStream(
	sessionId: string,
	onProgress: (status: string) => void,
	onError?: (error: Error) => void
): () => void {
	const eventSource = new EventSource(`/api/chat/progress/stream/${sessionId}`);

	eventSource.addEventListener('connected', () => {
		console.log('SSE connected for session:', sessionId);
	});

	eventSource.addEventListener('progress', (event) => {
		try {
			const data: ProgressEvent = JSON.parse(event.data);
			onProgress(data.status);
		} catch (e) {
			console.error('Failed to parse progress event:', e);
		}
	});

	eventSource.onerror = (error) => {
		console.error('SSE error:', error);
		onError?.(new Error('Progress stream disconnected'));
		eventSource.close();
	};

	// Return cleanup function
	return () => {
		eventSource.close();
	};
}
