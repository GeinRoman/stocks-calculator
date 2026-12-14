import { ApiClient } from './client.js';

export interface DesktopBridge {
	getCapability(): Promise<string>;
}

interface DesktopBackupBridge {
	saveBackup(filename: string, contents: string): Promise<'saved' | 'cancelled'>;
}

// The native host must expose this bridge only to the trusted loopback document.
// A desktop build fails closed when the bridge or origin is invalid.
export async function desktopCapability(origin: string, bridge: unknown): Promise<string> {
	let address: URL;
	try { address = new URL(origin); } catch { throw new Error('Invalid desktop origin'); }
	if (address.origin !== origin || address.protocol !== 'http:' || address.hostname !== '127.0.0.1' || !address.port) throw new Error('Invalid desktop origin');
	if (!bridge || typeof bridge !== 'object' || typeof (bridge as DesktopBridge).getCapability !== 'function') throw new Error('Desktop bridge unavailable');
	const capability = await (bridge as DesktopBridge).getCapability();
	if (typeof capability !== 'string' || !/^[0-9a-f]{64}$/.test(capability)) throw new Error('Invalid desktop capability');
	return capability;
}

export async function createDesktopClient(origin: string, bridge: unknown, fetcher?: typeof fetch): Promise<ApiClient> {
	const capability = await desktopCapability(origin, bridge);
	return new ApiClient({ mode: 'desktop', capability, fetch: fetcher });
}

// The native implementation must prompt for a destination and report cancellation.
export async function saveDesktopBackup(bridge: unknown, contents: string): Promise<'saved' | 'cancelled'> {
	if (!bridge || typeof bridge !== 'object' || typeof (bridge as DesktopBackupBridge).saveBackup !== 'function') throw new Error('Desktop backup dialog unavailable');
	const result = await (bridge as DesktopBackupBridge).saveBackup('snapshot.json', contents);
	if (result !== 'saved' && result !== 'cancelled') throw new Error('Invalid desktop backup result');
	return result;
}
