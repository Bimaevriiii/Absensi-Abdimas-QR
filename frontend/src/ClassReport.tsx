import { useEffect, useState } from 'react';
import { Download } from 'lucide-react';
import { apiFetch, apiJSON } from './api';
import Pagination from './Pagination';
import PersonPicker from './PersonPicker';
import DateRangePicker from './DateRangePicker';
import MonthlyAttendance, { statusClass } from './MonthlyAttendance';
import { dayLabel } from './reportDates';
import { schoolTime, type Person, type RecordItem } from './attendance';
import type { StudentProfiles } from './PeopleDirectory';

type Mode = 'daily' | 'person' | 'monthly';
type ReportRow = { person: Person; entries?: RecordItem[]; totals: Record<string, number> };
type Report = { rows: ReportRow[]; total: number; page: number; timezone: string };
const totals = ['Hadir', 'Terlambat', 'Izin', 'Sakit', 'Alpa', 'Belum absen'] as const;

export default function ClassReport({ people, profiles, today, revision, onPeriodChange }: {
  people: Person[]; profiles: StudentProfiles | null; today: string; revision: string;
  onPeriodChange: (from: string, to: string) => void;
}) {
  const [mode, setMode] = useState<Mode>('daily');
  const [date, setDate] = useState(today);
  const [month, setMonth] = useState(today.slice(0, 7));
  const [range, setRange] = useState({ from: today.slice(0, 7) + '-01', to: today });
  const [kind, setKind] = useState('murid');
  const [grade, setGrade] = useState('');
  const [parallel, setParallel] = useState('*');
  const [category, setCategory] = useState('all');
  const [department, setDepartment] = useState('');
  const [personID, setPersonID] = useState('');
  const [calendarPerson, setCalendarPerson] = useState<Person | null>(null);
  const [page, setPage] = useState(1);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [exporting, setExporting] = useState(false);
  const person = people.find(item => item.id === personID);
  const students = people.filter(item => item.role === 'murid');
  const grades = [...new Set(students.map(item => item.group_name))].sort();
  const parallels = [...new Set(students.filter(item => item.group_name === grade).map(item => item.class_parallel || ''))].sort();
  const departments = [...new Set(people.filter(item => item.role === 'guru' && (category === 'all' || item.employee_category === category)).map(item => item.group_name))].sort();
  const monthEnd = new Date(Number(month.slice(0, 4)), Number(month.slice(5, 7)), 0).getDate();
  const from = mode === 'daily' ? date : mode === 'person' ? range.from : month + '-01';
  const to = mode === 'daily' ? date : mode === 'person' ? range.to : [month + '-' + String(monthEnd).padStart(2, '0'), today].sort()[0];
  const ready = mode === 'person' ? Boolean(person) : kind === 'guru' || Boolean(grade);
  const query = new URLSearchParams({ mode, kind: mode === 'person' ? person?.role || 'murid' : kind, class: grade, parallel, employee_category: category, group: department, person_id: mode === 'person' ? personID : '', from, to, month }).toString();
  const [previousQuery, setPreviousQuery] = useState(query);
  if (previousQuery !== query) { setPreviousQuery(query); setPage(1); }
  // Share the applied period with the existing manual/correction form.
  useEffect(() => { onPeriodChange(from, to); }, [from, to]);
  useEffect(() => {
    setReport(null); setError('');
    if (!ready || !from || !to) { setBusy(false); return; }
    const controller = new AbortController();
    setBusy(true);
    apiJSON<Report>('/api/reports/class?' + query + '&page=' + page, { signal: controller.signal })
      .then(body => { if (!controller.signal.aborted) { setReport(body); setPage(body.page); } })
      .catch(cause => { if (!controller.signal.aborted) setError(cause.message); })
      .finally(() => { if (!controller.signal.aborted) setBusy(false); });
    return () => controller.abort();
  }, [query, ready, from, to, revision, page]);

  async function download(format: 'xlsx' | 'csv') {
    setExporting(true); setError('');
    try {
      const response = await apiFetch('/api/reports/class?' + query + '&format=' + format);
      if (!response.ok) { const body = await response.json().catch(() => ({})); throw Error(body.error || 'Ekspor gagal.'); }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement('a'); link.href = url;
      link.download = `absensi-${mode}-${from}-${to}.${format}`; link.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'Ekspor gagal.'); }
    finally { setExporting(false); }
  }

  function history(item: Person) { setPersonID(item.id); setMode('person'); }
  const entries = mode === 'daily' ? report?.rows.flatMap(row => (row.entries || []).map(entry => ({ person: row.person, entry }))) || []
    : (report?.rows[0]?.entries || []).map(entry => ({ person: report!.rows[0].person, entry }));

  return <section className="panel class-report">
    <div className="section-head"><div><h2>Rekap absensi</h2><p>Jam masuk, jam pulang, dan status kehadiran peserta.</p></div></div>
    <div className="report-tabs" role="tablist" aria-label="Jenis rekap">
      {([{ value: 'daily', label: 'Harian' }, { value: 'person', label: 'Per Orang' }, { value: 'monthly', label: 'Bulanan' }] as const).map(tab => <button type="button" key={tab.value} role="tab" aria-selected={mode === tab.value} aria-controls="report-content" id={'tab-' + tab.value} onClick={() => setMode(tab.value)}>{tab.label}</button>)}
    </div>
    <div id="report-content" role="tabpanel" aria-labelledby={'tab-' + mode}>
      <div className="report-tools">
        {mode !== 'person' && <>
          <label>Peserta rekap<select aria-label="Peserta rekap" value={kind} onChange={event => { setKind(event.target.value); setGrade(''); setParallel('*'); setCategory('all'); setDepartment(''); }}><option value="murid">Murid</option><option value="guru">Guru & Staf</option></select></label>
          {kind === 'murid' ? <>
            <label>Kelas rekap<select aria-label="Kelas rekap" value={grade} onChange={event => { setGrade(event.target.value); setParallel('*'); }}><option value="">Pilih kelas</option>{grades.map(value => <option key={value}>{value}</option>)}</select></label>
            <label>Paralel rekap<select aria-label="Paralel rekap" value={parallel} onChange={event => setParallel(event.target.value)}><option value="*">Semua paralel</option>{parallels.map(value => <option key={value} value={value}>{value || 'Belum diisi'}</option>)}</select></label>
          </> : <>
            <label>Kategori rekap<select aria-label="Kategori rekap" value={category} onChange={event => { setCategory(event.target.value); setDepartment(''); }}><option value="all">Guru & Staf</option><option value="guru">Guru</option><option value="staf">Staf</option></select></label>
            <label>Bagian rekap<select aria-label="Bagian rekap" value={department} onChange={event => setDepartment(event.target.value)}><option value="">Semua bagian</option>{departments.map(value => <option key={value}>{value}</option>)}</select></label>
          </>}
        </>}
        {mode === 'daily' && <><label>Tanggal rekap<input type="date" value={date} max={today} onChange={event => { if (event.target.value) setDate(event.target.value); }}/></label><button type="button" className="btn secondary" onClick={() => setDate(today)}>Hari ini</button></>}
        {mode === 'person' && <DateRangePicker from={range.from} to={range.to} today={today} onChange={(start, end) => setRange({ from: start, to: end })}/>}
        {mode === 'monthly' && <label>Bulan rekap<input type="month" value={month} max={today.slice(0, 7)} onChange={event => { if (event.target.value) { setMonth(event.target.value); setCalendarPerson(null); } }}/></label>}
        <button type="button" className="btn secondary" disabled={!report?.total || busy || exporting} onClick={() => void download('xlsx')}><Download size={16}/>Excel rekap</button>
        <button type="button" className="btn secondary" disabled={!report?.total || busy || exporting} onClick={() => void download('csv')}><Download size={16}/>CSV detail</button>
      </div>
      {mode === 'person' && <div className="report-person-picker"><PersonPicker people={people} profiles={profiles} value={personID} onChange={setPersonID} label="Peserta rekap per orang"/></div>}
      {error && <p className="account-error" role="alert">{error}</p>}
      {busy && <p role="status" className="field-note">Memuat rekap…</p>}
      {report && <>
        {mode === 'person' && report.rows[0] && <div className="person-report-heading"><h3>{report.rows[0].person.name}</h3><p>{report.rows[0].person.number} · {report.rows[0].person.group_name}</p><div className="report-totals">{totals.map(status => <span key={status}>{status} <strong>{report.rows[0].totals[status] || 0}</strong></span>)}</div></div>}
        <div className="table-scroll" tabIndex={0} role="region" aria-label={mode === 'monthly' ? 'Rekap bulanan' : mode === 'person' ? 'Riwayat per orang' : 'Rekap harian'}>
          {mode === 'monthly' ? <table><thead><tr><th>Nama</th><th>Nomor induk</th><th>Kelas / bagian</th>{totals.map(status => <th key={status}>{status}</th>)}<th>Detail</th></tr></thead><tbody>{report.rows.map(row => <tr key={row.person.id}><td>{row.person.name}</td><td className="mono">{row.person.number}</td><td>{row.person.group_name}{row.person.class_parallel ? ' / ' + row.person.class_parallel : ''}</td>{totals.map(status => <td key={status}>{row.totals[status] || 0}</td>)}<td><button type="button" className="text-btn" aria-label={'Detail bulanan ' + row.person.name + ' ' + row.person.number} onClick={() => setCalendarPerson(row.person)}>Lihat detail</button></td></tr>)}</tbody></table>
            : <table><thead><tr>{mode === 'daily' ? <><th>Nama</th><th>Nomor induk</th><th>Kelas / bagian</th></> : <th>Tanggal</th>}<th>Masuk</th><th>Pulang</th><th>Status</th><th>Terlambat</th><th>Keterangan</th>{mode === 'daily' && <th>Detail</th>}</tr></thead><tbody>{entries.map(({ person: item, entry }) => <tr key={item.id + entry.day}>
              {mode === 'daily' ? <><td>{item.name}</td><td className="mono">{item.number}</td><td>{item.group_name}{item.class_parallel ? ' / ' + item.class_parallel : ''}</td></> : <td>{dayLabel(entry.day)}</td>}
              <td className="mono">{schoolTime(entry.arrived, report.timezone)}</td><td className="mono">{entry.arrived && !entry.departed ? 'Belum pulang' : schoolTime(entry.departed, report.timezone)}</td><td><span className={'attendance-status ' + statusClass(entry.status)}>{entry.status}</span></td><td>{entry.late_minutes ? entry.late_minutes + ' menit' : '—'}</td><td>{entry.note || '—'}</td>{mode === 'daily' && <td><button type="button" className="text-btn" aria-label={'Riwayat ' + item.name + ' ' + item.number} onClick={() => history(item)}>Riwayat</button></td>}
            </tr>)}</tbody></table>}
        </div>
        <Pagination total={report.total} page={report.page} onChange={setPage} label="Halaman rekap" disabled={busy}/>
        {!report.total && <p className="field-note">Belum ada peserta pada filter ini.</p>}
        <p className="field-note">Hadir mencakup Tepat waktu dan Terlambat. Alpa mengikuti catatan petugas. Hari aktif tanpa catatan ditampilkan sebagai Belum absen.</p>
      </>}
      {!ready && <p className="field-note">{mode === 'person' ? 'Pilih peserta untuk menampilkan riwayat.' : 'Pilih kelas untuk menampilkan rekap.'}</p>}
    </div>
    {calendarPerson && <MonthlyAttendance person={calendarPerson} month={month} today={today} revision={revision} onClose={() => setCalendarPerson(null)}/>}
  </section>;
}
