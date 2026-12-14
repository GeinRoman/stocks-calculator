import { ApiClient } from './client.js';

export interface DesktopBridge {
	getCapability(): Promise<string>;
}

interface WailsBridge {
	GetCapability(): Promise<string>;
	SaveBackup(filename: string, contents: string): Promise<'saved' | 'cancelled'>;
}

// Wails exposes bindings only to its application origin. Do not expose this
// bridge to external navigations or load external frames into the webview.
export function desktopBridgeFromWindow(host: unknown): unknown {
	const binding = (host as { go?: { main?: { DesktopBridge?: WailsBridge } } })?.go?.main?.DesktopBridge;
	if (!binding || typeof binding.GetCapability !== 'function' || typeof binding.SaveBackup !== 'function') return undefined;
	return {
		getCapability: () => binding.GetCapability(),
		saveBackup: (filename: string, contents: string) => binding.SaveBackup(filename, contents)
	};
}

interface DesktopBackupBridge {
	saveBackup(filename: string, contents: string): Promise<'saved' | 'cancelled'>;
}

// The native host must expose this bridge only to the trusted loopback document.
// A desktop build fails closed when the bridge or origin is invalid.
export async function desktopCapability(origin: string, bridge: unknown): Promise<string> {
	let address: URL;
	try { address = new URL(origin); } catch { throw new Error('Invalid desktop origin'); }
	const loopback = address.protocol === 'http:' && address.hostname === '127.0.0.1' && !!address.port;
	const wailsLinux = address.protocol === 'wails:' && address.hostname === 'wails' && !address.port;
	const wailsWindows = address.protocol === 'http:' && address.hostname === 'wails.localhost' && !address.port;
	if ((!loopback && !wailsLinux && !wailsWindows) || address.username || address.password) throw new Error('Invalid desktop origin');
	if (!bridge || typeof bridge !== 'object' || typeof (bridge as DesktopBridge).getCapability !== 'function') throw new Error('Desktop bridge unavailable');
	const capability = await (bridge as DesktopBridge).getCapability();
	if (typeof capability !== 'string' || !/^[0-9a-f]{64}$/.test(capability)) throw new Error('Invalid desktop capability');
	return capability;
}

export async function createDesktopClient(origin: string, bridge: unknown, fetcher?: typeof fetch): Promise<ApiClient> {
	const capability = await desktopCapability(origin, bridge);
	return new ApiClient({ mode: 'desktop', capability, baseUrl: '/api', fetch: fetcher });
}

// The native implementation must prompt for a destination and report cancellation.
export async function saveDesktopBackup(bridge: unknown, contents: string): Promise<'saved' | 'cancelled'> {
	if (!bridge || typeof bridge !== 'object' || typeof (bridge as DesktopBackupBridge).saveBackup !== 'function') throw new Error('Desktop backup dialog unavailable');
	const result = await (bridge as DesktopBackupBridge).saveBackup('snapshot.json', contents);
	if (result !== 'saved' && result !== 'cancelled') throw new Error('Invalid desktop backup result');
	return result;
}
