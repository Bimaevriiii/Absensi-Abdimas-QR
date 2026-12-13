import { useEffect, useState } from 'react';
import { Download } from 'lucide-react';
import { apiFetch, apiJSON } from './api';
import type { Person } from './attendance';
type Report = {
    days: string[];
    rows: {
        person: Person;
        statuses: string[];
        totals: Record<string, number>;
    }[];
};
const statuses = ['Tepat waktu', 'Terlambat', 'Izin', 'Sakit', 'Alpa', 'Belum absen', 'Libur'];
export default function ClassReport({ people, today, revision }: {
    people: Person[];
    today: string;
    revision: string;
}) {
    const [grade, setGrade] = useState('');
    const [parallel, setParallel] = useState('*');
    const [from, setFrom] = useState(today);
    const [to, setTo] = useState(today);
    const [report, setReport] = useState<Report | null>(null);
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);
    const [exporting, setExporting] = useState(false);
    const students = people.filter(person => person.role === 'murid');
    const grades = [...new Set(students.map(person => person.group_name))].sort();
    const parallels = [...new Set(students.filter(person => person.group_name === grade).map(person => person.class_parallel || ''))].sort();
    const query = new URLSearchParams({ class: grade, parallel, from, to }).toString();
    useEffect(() => {
        setReport(null);
        setError('');
        if (!grade || !from || !to) {
            setBusy(false);
            return;
        }
        const controller = new AbortController();
        setBusy(true);
        apiJSON<Report>('/api/reports/class?' + query, { signal: controller.signal })
            .then(body => { if (!controller.signal.aborted) setReport(body); })
            .catch(cause => { if (!controller.signal.aborted) setError(cause.message); })
            .finally(() => { if (!controller.signal.aborted) setBusy(false); });
        return () => controller.abort();
    }, [query, grade, from, to, revision]);
    async function download() {
        setExporting(true);
        setError('');
        try {
            const response = await apiFetch('/api/reports/class?' + query + '&format=xlsx');
            if (!response.ok) {
                const body = await response.json().catch(() => ({}));
                throw Error(body.error || 'Ekspor gagal.');
            }
            const url = URL.createObjectURL(await response.blob());
            const link = document.createElement('a');
            link.href = url;
            link.download = `absensi-kelas-${grade.replace(/[^a-zA-Z0-9_-]/g, '_')}-${parallel === '*' ? 'semua' : parallel.replace(/[^a-zA-Z0-9_-]/g, '_')}-${from}-${to}.xlsx`;
            link.click();
            setTimeout(() => URL.revokeObjectURL(url), 1000);
        }
        catch (cause) {
            setError(cause instanceof Error ? cause.message : 'Ekspor gagal.');
        }
        finally {
            setExporting(false);
        }
    }
    return <section className="panel class-report">
    <div className="section-head"><div><h2>Rekap per kelas</h2><p>Status harian dan total kehadiran setiap murid.</p></div></div>
    <div className="report-tools">
      <label>Kelas rekap<select aria-label="Kelas rekap" value={grade} onChange={event => { setGrade(event.target.value); setParallel('*'); }}><option value="">Pilih kelas</option>{grades.map(value => <option key={value}>{value}</option>)}</select></label>
      <label>Paralel rekap<select aria-label="Paralel rekap" value={parallel} onChange={event => setParallel(event.target.value)}><option value="*">Semua paralel</option>{parallels.map(value => <option key={value} value={value}>{value || 'Belum diisi'}</option>)}</select></label>
      <label>Dari tanggal rekap<input type="date" value={from} max={to} onChange={event => setFrom(event.target.value)}/></label>
      <label>Sampai tanggal rekap<input type="date" value={to} min={from} max={today} onChange={event => setTo(event.target.value)}/></label>
      <button className="btn secondary" disabled={!report?.rows.length || busy || exporting} onClick={() => void download()}><Download size={16}/>{exporting ? 'Mengunduh…' : 'Unduh Excel kelas'}</button>
    </div>
    {error && <p className="account-error" role="alert">{error}</p>}
    {busy && <p role="status">Memuat rekap kelas…</p>}
    {report && <><div className="table-scroll" tabIndex={0} role="region" aria-label="Rekap kelas harian"><table><thead><tr><th>Nama siswa</th><th>NIS Lokal</th><th>Paralel</th>{report.days.map(day => <th key={day}>{day}</th>)}{statuses.map(status => <th key={status}>{status}</th>)}</tr></thead><tbody>{report.rows.map(row => <tr key={row.person.id}><td>{row.person.name}</td><td className="mono">{row.person.number}</td><td>{row.person.class_parallel || '—'}</td>{row.statuses.map((status, i) => <td key={report.days[i]}>{status}</td>)}{statuses.map(status => <td key={status}>{row.totals[status] || 0}</td>)}</tr>)}</tbody></table></div><p className="field-note">{report.rows.length} murid. Periode maksimal 366 hari. Libur mengikuti jadwal murid pada tanggal terkait.</p></>}
    {!grade && <p className="field-note">Pilih kelas untuk menampilkan rekap.</p>}
  </section>;
}
