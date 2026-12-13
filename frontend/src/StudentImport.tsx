import { useState, type FormEvent } from 'react';
import { Download, Upload, X } from 'lucide-react';
import { apiFetch, apiJSON, useDialog } from './api';
import Pagination, { usePagination } from './Pagination';

type DirectoryKind = 'murid' | 'guru';
const directoryPath = (kind: DirectoryKind) => kind === 'murid' ? '/api/students' : '/api/employees';
const xlsxType = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';
const maxUpload = 1024 * 1024;

type Issue = { row: number; column: string; reason: string };
type ImportResult = { new: number; added: number; skipped: Issue[]; errors: Issue[] };
type Mode = 'preview' | 'commit';

function ImportIssues({ title, issues }: { title: string; issues: Issue[] }) {
  const paging = usePagination(issues, JSON.stringify(issues));
  if (!issues.length) return null;
  return <section className="student-import-issues" aria-label={title}>
    <h3>{title} ({issues.length})</h3>
    <ul>{paging.items.map(issue => <li key={issue.row + '-' + issue.column}>
      <strong>Baris {issue.row} · {issue.column}</strong>
      <span>{issue.reason}</span>
    </li>)}</ul>
    <Pagination total={issues.length} page={paging.page} onChange={paging.setPage} label={title}/>
  </section>;
}

function ImportDialog({ kind, onClose, onImported }: { kind: DirectoryKind; onClose: () => void; onImported: () => Promise<void> }) {
  const noun = kind === 'murid' ? 'murid' : 'guru/staf';
  const importPath = directoryPath(kind) + '/import';
  const [file, setFile] = useState<File | null>(null);
  const [result, setResult] = useState<ImportResult | null>(null);
  const [busy, setBusy] = useState<Mode | null>(null);
  const [error, setError] = useState('');
  const [completed, setCompleted] = useState(false);

  const close = () => { if (!busy) onClose(); };
  const dialog = useDialog<HTMLFormElement>(true, close);
  const canSave = result && result.new > 0 && !result.errors.length && !completed;

  async function send(mode: Mode) {
    if (!file || busy || (mode === 'commit' && !canSave)) return;
    setError('');
    if (mode === 'preview') setResult(null);
    if (!/\.xlsx$/i.test(file.name)) {
      setError('Pilih file dengan ekstensi .xlsx.');
      return;
    }
    if (file.size > maxUpload) {
      setError('Ukuran file maksimal 1 MiB.');
      return;
    }

    setBusy(mode);
    try {
      const response = await apiJSON<ImportResult>(importPath + '?mode=' + mode, {
        method: 'POST',
        headers: { 'Content-Type': xlsxType },
        body: file,
      }, 'Impor gagal. Periksa file dan coba lagi.');
      setResult(response);
      if (mode === 'commit') {
        setCompleted(true);
        await onImported();
      }
    } catch (cause) {
      const failure = cause as Error & { status?: number; body?: ImportResult };
      if (failure.status === 422 && Array.isArray(failure.body?.errors)) setResult(failure.body);
      setError(failure.status === 413 ? 'Ukuran file maksimal 1 MiB.' : failure.message);
    } finally {
      setBusy(null);
    }
  }

  function preview(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    void send('preview');
  }

  return <div className="modal-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) close(); }}>
    <form className="modal student-import-form" ref={dialog} role="dialog" aria-modal="true" aria-label={'Impor Excel ' + noun} onSubmit={preview}>
      <div className="modal-head">
        <div><h2>Impor Excel {noun}</h2><p>{kind === 'murid' ? 'Isi sheet Murid pada contoh Excel. Gunakan format Teks untuk NIS Lokal, NISN, dan NIK.' : 'Isi sheet Guru & Staf. Gunakan format Teks untuk NIP. Isi kategori guru atau staf.'}</p></div>
        <button type="button" className="icon-btn" aria-label="Tutup impor" onClick={close} disabled={!!busy}><X size={20}/></button>
      </div>
      <label>File Excel (.xlsx, maksimal 1 MiB)
        <input type="file" accept=".xlsx" disabled={!!busy} onChange={event => {
          setFile(event.target.files?.[0] ?? null);
          setResult(null);
          setError('');
          setCompleted(false);
        }}/>
      </label>
      {error && <p className="account-error" role="alert">{error}</p>}
      {result && <div className="student-import-result">
        <p role="status">
          <strong>{completed ? result.added + ' ' + noun + ' ditambahkan' : result.new + ' ' + noun + ' baru'}</strong>
          <span>{result.skipped.length} baris dilewati</span>
        </p>
        <ImportIssues title="Perlu diperbaiki" issues={result.errors}/>
        <ImportIssues title="Baris yang dilewati" issues={result.skipped}/>
      </div>}
      <div className="modal-actions">
        {completed
          ? <button type="button" className="btn" onClick={close} disabled={!!busy}>Selesai</button>
          : <>
            <button type="submit" className="btn secondary" disabled={!file || !!busy}>{busy === 'preview' ? 'Memeriksa…' : 'Periksa file'}</button>
            <button type="button" className="btn" disabled={!canSave || !!busy} onClick={() => void send('commit')}>{busy === 'commit' ? 'Menyimpan…' : 'Simpan ' + noun + ' baru'}</button>
          </>}
      </div>
    </form>
  </div>;
}

export default function StudentImport({ kind = 'murid', exportQuery = '', disabled, onImported }: { kind?: DirectoryKind; exportQuery?: string; disabled: boolean; onImported: () => Promise<void> }) {
  const [open, setOpen] = useState(false);
  const [downloading, setDownloading] = useState(false);
  const [error, setError] = useState('');

  async function download(mode: 'template' | 'data') {
    setDownloading(true);
    setError('');
    try {
      const response = await apiFetch(directoryPath(kind) + (mode === 'template' ? '/import/template' : '/export?' + exportQuery));
      if (!response.ok) throw Error('Excel gagal diunduh. Periksa sesi dan coba lagi.');
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement('a');
      link.href = url;
      link.download = `${mode === 'template' ? 'contoh-impor' : 'data'}-${kind === 'murid' ? 'murid' : 'guru-staf'}.xlsx`;
      link.click();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Contoh Excel gagal diunduh.');
    } finally {
      setDownloading(false);
    }
  }

  return <div className="student-import">
    <button className="btn secondary" type="button" onClick={() => void download('template')} disabled={downloading}><Download size={16}/>{downloading ? 'Mengunduh…' : 'Unduh contoh Excel'}</button>
    <button className="btn secondary" type="button" onClick={() => setOpen(true)} disabled={disabled}><Upload size={16}/>Impor Excel</button>
    <button className="btn secondary" type="button" onClick={() => void download('data')} disabled={downloading || disabled}><Download size={16}/>Ekspor data</button>
    {error && <p className="account-error" role="alert">{error}</p>}
    {open && <ImportDialog kind={kind} onClose={() => setOpen(false)} onImported={onImported}/>}
  </div>;
}
