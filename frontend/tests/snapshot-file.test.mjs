import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import ts from 'typescript';

const source = await readFile(new URL('../src/lib/logic/snapshot-file.ts', import.meta.url), 'utf8');
const code = ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext } }).outputText;
const { MAX_SNAPSHOT_BYTES, SnapshotFileTooLargeError, readSnapshotFile, installSelectedSnapshot } = await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`);

test('reading and confirming a backup preserves its raw 64-bit IDs', async () => {
	const raw = '{"version":1,"id":9007199254740993}', calls = [];
	const draft = await readSnapshotFile({ name: 'backup.json', size: raw.length, text: async () => raw });
	assert.deepEqual(draft, { name: 'backup.json', raw });
	assert.equal(await installSelectedSnapshot(draft, async value => { calls.push(value); return true; }), true);
	assert.deepEqual(calls, [raw]);
});

test('cancelling a selection never installs it', async () => {
	let called = false;
	assert.equal(await installSelectedSnapshot(null, async () => { called = true; return true; }), null);
	assert.equal(called, false);
});

test('malformed, non-object, oversized, and unreadable files are rejected', async () => {
	for (const raw of ['{', 'null', '[]', '1', '"text"']) {
		await assert.rejects(readSnapshotFile({ name: 'bad', size: raw.length, text: async () => raw }));
	}
	let read = false;
	await assert.rejects(readSnapshotFile({ name: 'large', size: MAX_SNAPSHOT_BYTES + 1, text: async () => { read = true; return '{}'; } }), SnapshotFileTooLargeError);
	assert.equal(read, false);
	await assert.rejects(readSnapshotFile({ name: 'bad', size: 2, text: async () => { throw new Error('read failed'); } }), /read failed/);
});

test('failed installation propagates without reporting success', async () => {
	const draft = { name: 'backup.json', raw: '{}' };
	await assert.rejects(installSelectedSnapshot(draft, async () => { throw new Error('offline'); }), /offline/);
	assert.equal(await installSelectedSnapshot(draft, async () => false), false);
});
