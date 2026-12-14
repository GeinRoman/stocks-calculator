import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import ts from 'typescript';

const compile = source => ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext } }).outputText;
const dataUrl = code => `data:text/javascript;base64,${Buffer.from(code).toString('base64')}`;
const clientSource = await readFile(new URL('../src/lib/api/client.ts', import.meta.url), 'utf8');
const startupSource = await readFile(new URL('../src/lib/api/desktop-startup.ts', import.meta.url), 'utf8');
const startup = compile(startupSource).replace('./client.js', dataUrl(compile(clientSource)));
const { desktopCapability, createDesktopClient, desktopBridgeFromWindow, saveDesktopBackup } = await import(dataUrl(startup));

test('desktop startup obtains capability through the native bridge and uses it only in request headers', async () => {
	const capability = 'ab'.repeat(32), calls = [];
	let bridgeCalls = 0;
	const client = await createDesktopClient('http://127.0.0.1:4567', {
		async getCapability() { bridgeCalls++; return capability; }
	}, async (url, init) => {
		calls.push([url, init]);
		return new Response(JSON.stringify([{ name: 'local', default: true }]), { status: 200 });
	});
	assert.equal(bridgeCalls, 1);
	assert.equal(calls.length, 0);
	assert.deepEqual(await client.request('/getprofiles'), [{ name: 'local', default: true }]);
	assert.equal(calls[0][0], '/api/getprofiles');
	assert.equal(calls[0][1].headers.get('X-Desktop-Capability'), capability);
	assert.equal(calls[0][1].headers.get('Authorization'), null);
});

test('desktop startup rejects untrusted origins before invoking the bridge', async () => {
	let bridgeCalls = 0;
	const bridge = { async getCapability() { bridgeCalls++; return 'ab'.repeat(32); } };
	for (const origin of ['null', 'https://127.0.0.1:4567', 'http://localhost:4567', 'http://127.0.0.1', 'http://evil.example:4567', 'wails://evil/']) {
		await assert.rejects(desktopCapability(origin, bridge), /Invalid desktop origin/);
	}
	assert.equal(bridgeCalls, 0);
});

test('Wails bridge adapts native methods and supports only its known application origins', async () => {
	const capability = 'ab'.repeat(32), calls = [];
	const bridge = desktopBridgeFromWindow({ go: { main: { DesktopBridge: {
		GetCapability: async () => capability,
		SaveBackup: async (name, value) => { calls.push([name, value]); return 'saved'; }
	} } } });
	for (const origin of ['wails://wails/', 'http://wails.localhost/']) assert.equal(await desktopCapability(origin, bridge), capability);
	assert.equal(await saveDesktopBackup(bridge, '{}'), 'saved');
	assert.deepEqual(calls, [['snapshot.json', '{}']]);
	assert.equal(desktopBridgeFromWindow({}), undefined);
});

test('desktop startup fails closed on a missing, failing or invalid bridge', async () => {
	const origin = 'http://127.0.0.1:4567';
	for (const bridge of [undefined, {}, { getCapability: 'not a function' }, { getCapability: async () => '' }, { getCapability: async () => { throw new Error('unavailable'); } }]) {
		await assert.rejects(createDesktopClient(origin, bridge));
	}
});

test('desktop backup passes raw snapshot to the native save dialog and handles cancellation', async () => {
	const raw = '{"id":9007199254740993}';
	for (const result of ['saved', 'cancelled']) {
		const calls = [];
		const bridge = { async saveBackup(filename, contents) { calls.push([filename, contents]); return result; } };
		assert.equal(await saveDesktopBackup(bridge, raw), result);
		assert.deepEqual(calls, [['snapshot.json', raw]]);
	}
	await assert.rejects(saveDesktopBackup({}, raw), /unavailable/);
	await assert.rejects(saveDesktopBackup({ saveBackup: async () => 'unexpected' }, raw), /Invalid/);
	await assert.rejects(saveDesktopBackup({ saveBackup: async () => { throw new Error('disk error'); } }, raw), /disk error/);
});

test('desktop and web startup remain explicitly separated and desktop hides account controls', async () => {
	const page = await readFile(new URL('../src/routes/+page.svelte', import.meta.url), 'utf8');
	const portfolio = await readFile(new URL('../src/lib/components/portfolio-app.svelte', import.meta.url), 'utf8');
	const start = page.indexOf('if (desktopBuild) {', page.indexOf('onMount(() =>'));
	const desktopBranch = page.slice(start, page.indexOf('\n\t\ttry {', start));
	assert.match(page, /import\.meta\.env\.VITE_DESKTOP === '1'/);
	assert.match(desktopBranch, /createDesktopClient/);
	assert.match(desktopBranch, /authenticated\(\)/);
	assert.match(desktopBranch, /authState = 'desktop-error'/);
	assert.doesNotMatch(desktopBranch, /localStorage|refresh\(|authState = 'login'/);
	assert.match(page, /showLogout=\{!desktopBuild\}/);
	assert.match(portfolio, /\{#if showLogout\}<Button[^>]*aria-label="Выйти"/);
	assert.match(portfolio, /\{#if showLogout\}<AlertDialog.Root/);
});
