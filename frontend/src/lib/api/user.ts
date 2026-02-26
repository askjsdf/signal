import { api } from './api';

export interface User {
	id: number;
	username: string;
	is_admin: boolean;
	workflow_id?: string;
	created_at: string;
	updated_at: string;
}

export interface CreateUserRequest {
	username: string;
	password: string;
	is_admin?: boolean;
	workflow_id?: string;
}

export interface UpdateUserRequest {
	username?: string;
	password?: string;
	is_admin?: boolean;
	workflow_id?: string;
}

export interface ListUsersResponse {
	users: User[];
}

export async function listUsers(): Promise<User[]> {
	const resp: ListUsersResponse = await api.get('admin/users').json();
	return resp.users;
}

export async function getUser(id: number): Promise<User> {
	return api.get(`admin/users/${id}`).json();
}

export async function createUser(data: CreateUserRequest): Promise<{ id: number }> {
	return api.post('admin/users', { json: data }).json();
}

export async function updateUser(id: number, data: UpdateUserRequest): Promise<void> {
	await api.patch(`admin/users/${id}`, { json: data });
}

export async function deleteUser(id: number): Promise<void> {
	await api.delete(`admin/users/${id}`);
}
