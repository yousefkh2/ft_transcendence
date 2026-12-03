import { setToken } from '../auth/session';
import { request } from './client';

// code is only needed when the account has two-factor login on.
export async function login(email: string, password: string, code?: string) {
	const { token } = await request<{ token: string }>('/api/auth/login', {
		method: 'POST',
		body: { email, password, code },
		auth: false,
	});
	setToken(token);
}

export async function register(username: string, email: string, password: string, learningLanguage: string) {
	await request<{ id: string }>('/api/auth/register', {
		method: 'POST',
		body: { username, email, password, learningLanguage },
		auth: false,
	});
}
