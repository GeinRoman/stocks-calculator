export interface TokenStorage {
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
	removeItem(key: string): void;
}

export interface AccessToken { access_token: string; expires_at: string }
export interface AuthResponse { token: AccessToken; ref_token: string; profiles: { name: string; default: boolean }[] }
export const REFRESH_TOKEN_KEY = 'stocks-calculator-refresh-token';

export class HttpError extends Error {
	constructor(public readonly status: number, message: string) { super(message || `HTTP ${status}`); this.name = 'HttpError'; }
}

export class SessionExpiredError extends Error {
	constructor() { super('Session expired'); this.name = 'SessionExpiredError'; }
}

type RequestOptions = { method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'; signal?: AbortSignal } &
	({ body?: unknown; rawJson?: never } | { body?: never; rawJson: string });
type ClientOptions = {
	baseUrl?: string;
	fetch?: typeof fetch;
	onSessionExpired?: () => void;
	now?: () => number;
} & ({ mode?: 'web'; storage: TokenStorage } | { mode: 'desktop'; capability: string });

// One client instance belongs to one browser session; do not share it between SSR requests.
export class ApiClient {
	private readonly baseUrl: string;
	private readonly storage: TokenStorage | undefined;
	private readonly desktopCapability: string | undefined;
	private readonly fetcher: typeof fetch;
	private readonly onSessionExpired?: () => void;
	private readonly now: () => number;
	private token: AccessToken | null = null;
	private generation = 0;
	private refreshPromise: Promise<void> | null = null;

	constructor(options: ClientOptions) {
		this.baseUrl = (options.baseUrl ?? '').replace(/\/$/, '');
		if (options.mode === 'desktop') {
			if (!/^[0-9a-f]{64}$/.test(options.capability) || !/^(?:\/[a-zA-Z0-9_-]+)*$/.test(this.baseUrl)) throw new Error('Invalid desktop client configuration');
			this.desktopCapability = options.capability;
		} else {
			this.storage = options.storage;
		}
		this.fetcher = options.fetch ?? globalThis.fetch.bind(globalThis);
		this.onSessionExpired = options.onSessionExpired;
		this.now = options.now ?? Date.now;
	}

	private async send(path: string, options: RequestOptions, token?: string): Promise<Response> {
		const headers = new Headers();
		if (this.desktopCapability) {
			if (!path.startsWith('/') || path.startsWith('//') || /[\x00-\x20\x7f\\]/.test(path)) throw new Error('Invalid desktop API path');
			headers.set('X-Desktop-Capability', this.desktopCapability);
		}
		if (token) headers.set('Authorization', `Bearer ${token}`);
		if (options.body !== undefined || options.rawJson !== undefined) headers.set('Content-Type', 'application/json');
		return this.fetcher(`${this.baseUrl}${path}`, {
			method: options.method ?? 'GET', headers, signal: options.signal,
			...(this.desktopCapability ? { redirect: 'error' as const, credentials: 'omit' as const, cache: 'no-store' as const } : {}),
			body: options.rawJson !== undefined ? options.rawJson : options.body === undefined ? undefined : JSON.stringify(options.body)
		});
	}

	private async ensureOk(response: Response): Promise<void> {
		if (response.status !== 200) throw new HttpError(response.status, (await response.text()).trim());
	}

	private validToken(value: AccessToken): boolean {
		return typeof value?.access_token === 'string' && value.access_token.length > 0 &&
			typeof value.expires_at === 'string' && Number.isFinite(Date.parse(value.expires_at)) && Date.parse(value.expires_at) > this.now();
	}

	async authenticate(path: '/login' | '/createuser', user: string, pass: string): Promise<AuthResponse> {
		if (this.desktopCapability) throw new Error('Authentication is unavailable in desktop mode');
		const generation = this.generation;
		const response = await this.send(path, { method: 'POST', body: { user, pass } });
		await this.ensureOk(response);
		const data = await response.json() as AuthResponse;
		if (!this.validToken(data?.token) || typeof data.ref_token !== 'string' || !data.ref_token || !Array.isArray(data.profiles)) throw new Error('Invalid authentication response');
		if (generation !== this.generation) throw new SessionExpiredError();
		this.storage!.setItem(REFRESH_TOKEN_KEY, data.ref_token);
		this.generation++;
		this.refreshPromise = null;
		this.token = { ...data.token };
		return data;
	}

	logout(): void {
		if (this.desktopCapability) throw new Error('Logout is unavailable in desktop mode');
		this.generation++;
		this.token = null;
		this.refreshPromise = null;
		this.storage!.removeItem(REFRESH_TOKEN_KEY);
	}

	private expire(generation: number): void {
		if (generation !== this.generation) return;
		this.generation++;
		this.token = null;
		this.refreshPromise = null;
		try { this.storage!.removeItem(REFRESH_TOKEN_KEY); } finally { this.onSessionExpired?.(); }
	}

	async refresh(): Promise<void> {
		if (this.desktopCapability) throw new Error('Token refresh is unavailable in desktop mode');
		if (this.refreshPromise) return this.refreshPromise;
		const generation = this.generation;
		const promise = (async () => {
			try {
				const refreshToken = this.storage!.getItem(REFRESH_TOKEN_KEY);
				if (!refreshToken) throw new SessionExpiredError();
				const response = await this.send('/reftoken', { method: 'POST', body: refreshToken });
				await this.ensureOk(response);
				const token = await response.json() as AccessToken;
				if (!this.validToken(token)) throw new Error('Invalid refresh response');
				if (generation !== this.generation) throw new SessionExpiredError();
				this.token = token;
			} catch (error) {
				this.expire(generation);
				throw error;
			}
		})();
		this.refreshPromise = promise;
		try { await promise; } finally { if (this.refreshPromise === promise) this.refreshPromise = null; }
	}

	async requestText(path: string, options: RequestOptions = {}): Promise<string> {
		if (this.desktopCapability) {
			const response = await this.send(path, options);
			await this.ensureOk(response);
			return response.text();
		}
		if (!this.token || !this.validToken(this.token)) await this.refresh();
		const generation = this.generation;
		const usedToken = this.token!.access_token;
		let response = await this.send(path, options, usedToken);
		if (response.status === 401) {
			if (generation !== this.generation) throw new SessionExpiredError();
			if (this.token?.access_token === usedToken) await this.refresh();
			response = await this.send(path, options, this.token!.access_token);
			if (response.status === 401) { this.expire(generation); throw new SessionExpiredError(); }
		}
		if (generation !== this.generation) throw new SessionExpiredError();
		await this.ensureOk(response);
		return response.text();
	}

	async request<T>(path: string, options: RequestOptions = {}): Promise<T> {
		const text = await this.requestText(path, options);
		return (text ? JSON.parse(text) : undefined) as T;
	}

	// Snapshot files contain 64-bit IDs that JavaScript numbers cannot always represent.
	async requestRawJSON(path: string, rawJson: string): Promise<void> {
		await this.requestText(path, { method: 'POST', rawJson });
	}
}
