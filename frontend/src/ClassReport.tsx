import { useEffect, useState } from 'react';
import { Download } from 'lucide-react';
import { apiFetch, apiJSON } from './api';
import Pagination from './Pagination';
import type { Person } from './attendance';

type Report = {
  days: string[];
  rows: { person: Person; statuses: string[]; totals: Record<string, number> }[];
  total: number; page: number;
};
const statuses = ['Tepat waktu', 'Terlambat', 'Izin', 'Sakit', 'Alpa', 'Belum absen', 'Libur'];

export default function ClassReport({ people, today, revision, from, to, onPeriodChange }: {
  people: Person[]; today: string; revision: string; from: string; to: string;
  onPeriodChange: (from: string, to: string) => void;
}) {
  const [kind, setKind] = useState('murid');
  const [grade, setGrade] = useState('');
  const [parallel, setParallel] = useState('*');
  const [category, setCategory] = useState('all');
  const [department, setDepartment] = useState('');
  const [page, setPage] = useState(1);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [exporting, setExporting] = useState(false);
  const students = people.filter(person => person.role === 'murid');
  const grades = [...new Set(students.map(person => person.group_name))].sort();
  const parallels = [...new Set(students.filter(person => person.group_name === grade).map(person => person.class_parallel || ''))].sort();
  const departments = [...new Set(people.filter(person => person.role === 'guru' && (category === 'all' || person.employee_category === category)).map(person => person.group_name))].sort();
  const query = new URLSearchParams({ kind, class: grade, parallel, employee_category: category, group: department, from, to }).toString();
  const [previousQuery, setPreviousQuery] = useState(query);
  if (previousQuery !== query) { setPreviousQuery(query); setPage(1); }

  useEffect(() => {
    setReport(null);
    setError('');
    if ((kind === 'murid' && !grade) || !from || !to) { setBusy(false); return; }
    const controller = new AbortController();
    setBusy(true);
    apiJSON<Report>('/api/reports/class?' + query + '&page=' + page, { signal: controller.signal })
      .then(body => { if (!controller.signal.aborted) { setReport(body); setPage(body.page); } })
      .catch(cause => { if (!controller.signal.aborted) setError(cause.message); })
      .finally(() => { if (!controller.signal.aborted) setBusy(false); });
    return () => controller.abort();
  }, [query, kind, grade, from, to, revision, page]);

  async function download(format: 'xlsx' | 'csv') {
    setExporting(true); setError('');
    try {
      const response = await apiFetch('/api/reports/class?' + query + '&format=' + format);
      if (!response.ok) { const body = await response.json().catch(() => ({})); throw Error(body.error || 'Ekspor gagal.'); }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement('a'); link.href = url;
      link.download = `absensi-${kind}-${from}-${to}.${format}`; link.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'Ekspor gagal.'); }
    finally { setExporting(false); }
  }

  return <section className="panel class-report">
    <div className="section-head"><div><h2>Rekap absensi</h2><p>Status harian dan total kehadiran sesuai kategori peserta.</p></div></div>
    <div className="report-tools">
      <label>Peserta rekap<select value={kind} onChange={event => { setKind(event.target.value); setGrade(''); setParallel('*'); setCategory('all'); setDepartment(''); }}><option value="murid">Murid</option><option value="guru">Guru & Staf</option></select></label>
      {kind === 'murid' ? <>
        <label>Kelas rekap<select aria-label="Kelas rekap" value={grade} onChange={event => { setGrade(event.target.value); setParallel('*'); }}><option value="">Pilih kelas</option>{grades.map(value => <option key={value}>{value}</option>)}</select></label>
        <label>Paralel rekap<select aria-label="Paralel rekap" value={parallel} onChange={event => setParallel(event.target.value)}><option value="*">Semua paralel</option>{parallels.map(value => <option key={value} value={value}>{value || 'Belum diisi'}</option>)}</select></label>
      </> : <>
        <label>Kategori rekap<select value={category} onChange={event => { setCategory(event.target.value); setDepartment(''); }}><option value="all">Guru & Staf</option><option value="guru">Guru</option><option value="staf">Staf</option></select></label>
        <label>Bagian rekap<select value={department} onChange={event => setDepartment(event.target.value)}><option value="">Semua bagian</option>{departments.map(value => <option key={value}>{value}</option>)}</select></label>
      </>}
      <label>Dari tanggal rekap<input type="date" value={from} max={to} onChange={event => onPeriodChange(event.target.value, to)}/></label>
      <label>Sampai tanggal rekap<input type="date" value={to} min={from} max={today} onChange={event => onPeriodChange(from, event.target.value)}/></label>
      <button type="button" className="btn secondary" onClick={() => onPeriodChange(today, today)}>Hari ini</button>
      <button type="button" className="btn secondary" disabled={!report?.total || busy || exporting} onClick={() => void download('xlsx')}><Download size={16}/>Excel rekap</button>
      <button type="button" className="btn secondary" disabled={!report?.total || busy || exporting} onClick={() => void download('csv')}><Download size={16}/>CSV detail</button>
    </div>
    {error && <p className="account-error" role="alert">{error}</p>}
    {busy && <p role="status" className="field-note">Memuat rekap…</p>}
    {report && <>
      <div className="table-scroll" tabIndex={0} role="region" aria-label="Rekap harian"><table><thead><tr><th>Nama</th><th>{kind === 'murid' ? 'NIS Lokal' : 'NIP'}</th><th>{kind === 'murid' ? 'Paralel' : 'Kategori / bagian'}</th>{report.days.map(day => <th key={day}>{day}</th>)}{statuses.map(status => <th key={status}>{status}</th>)}</tr></thead><tbody>{report.rows.map(row => <tr key={row.person.id}><td>{row.person.name}</td><td className="mono">{row.person.number}</td><td>{kind === 'murid' ? row.person.class_parallel || '—' : `${row.person.employee_category === 'staf' ? 'Staf' : 'Guru'} · ${row.person.group_name}`}</td>{row.statuses.map((status, i) => <td key={report.days[i]}>{status}</td>)}{statuses.map(status => <td key={status}>{row.totals[status] || 0}</td>)}</tr>)}</tbody></table></div>
      <Pagination total={report.total} page={report.page} onChange={setPage} label="Halaman rekap" disabled={busy}/>
      {!report.total && <p className="field-note">Belum ada peserta pada filter ini.</p>}
      <p className="field-note">Periode maksimal 366 hari. Libur mengikuti jadwal kategori peserta. Belum absen berarti belum ada catatan.</p>
    </>}
    {kind === 'murid' && !grade && <p className="field-note">Pilih kelas untuk menampilkan rekap.</p>}
  </section>;
}
