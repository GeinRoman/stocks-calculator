export const MAX_SNAPSHOT_BYTES = 32 * 1024 * 1024;

export interface SnapshotDraft { name: string; raw: string }
export class SnapshotFileTooLargeError extends Error {}

export async function readSnapshotFile(file: Pick<File, 'name' | 'size' | 'text'>): Promise<SnapshotDraft> {
	if (file.size > MAX_SNAPSHOT_BYTES) throw new SnapshotFileTooLargeError();
	const raw = await file.text();
	const value: unknown = JSON.parse(raw);
	if (!value || typeof value !== 'object' || Array.isArray(value)) throw new Error('Invalid snapshot');
	return { name: file.name, raw };
}

// A cancelled selection cannot be installed; only the confirmed raw file is sent.
export async function installSelectedSnapshot(
	draft: SnapshotDraft | null, install: (raw: string) => Promise<boolean>
): Promise<boolean | null> {
	if (!draft) return null;
	return install(draft.raw);
}
