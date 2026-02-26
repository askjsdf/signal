import { api } from './api';

export interface LoginResponse {
	user_id: number;
	is_admin: boolean;
}

export interface CurrentUser {
	user_id: number;
	username?: string;
	is_admin: boolean;
	workflow_id?: string;
	nickname?: string;
	avatar?: string;
}

export interface UpdateProfileRequest {
	nickname?: string;
	avatar?: string;
}

export async function login(username: string, password: string): Promise<LoginResponse> {
	return api.post('sessions', {
		json: {
			username: username,
			password: password
		}
	}).json();
}

export async function logout() {
	return api.delete('sessions');
}

export async function getCurrentUser(): Promise<CurrentUser> {
	return api.get('sessions/current').json();
}

export async function updateProfile(data: UpdateProfileRequest): Promise<void> {
	await api.put('profile', { json: data });
}
