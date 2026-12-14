import { useEffect, useState } from 'react';
import { X } from 'lucide-react';
import { apiJSON, useDialog } from './api';
import { schoolTime, type Person, type RecordItem } from './attendance';
import { calendarOffset, dayLabel, monthDays } from './reportDates';

type Detail = { rows: { entries: RecordItem[]; totals: Record<string, number> }[]; timezone: string };
export const statusClass = (status: string) => ({ 'Tepat waktu': 'present', Terlambat: 'late', Izin: 'excused', Sakit: 'sick', Alpa: 'absent', 'Belum absen': 'unrecorded', Libur: 'holiday' }[status] || '');
const shortStatus: Record<string, string> = { 'Tepat waktu': 'H', Terlambat: 'T', Izin: 'I', Sakit: 'S', Alpa: 'A', 'Belum absen': 'B', Libur: 'L' };

export default function MonthlyAttendance({ person, month, today, revision, onClose }: {
  person: Person; month: string; today: string; revision: string; onClose: () => void;
}) {
  const ref = useDialog<HTMLDivElement>(true, onClose, true);
  const [detail, setDetail] = useState<Detail | null>(null);
  const [error, setError] = useState('');
  const [day, setDay] = useState(month === today.slice(0, 7) ? today : month + '-01');
  useEffect(() => {
    const controller = new AbortController();
    setError(''); setDetail(null);
    const days = monthDays(month);
    const query = new URLSearchParams({ mode: 'person', person_id: person.id, kind: person.role, from: days[0], to: days[days.length - 1] > today ? today : days[days.length - 1] });
    apiJSON<Detail>('/api/reports/class?' + query, { signal: controller.signal })
      .then(body => { if (!controller.signal.aborted) setDetail(body); })
      .catch(cause => { if (!controller.signal.aborted) setError(cause.message); });
    return () => controller.abort();
  }, [person.id, person.role, month, today, revision]);
  const entries = detail?.rows[0]?.entries || [];
  const selected = entries.find(entry => entry.day === day);
  return <div className="report-drawer-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) onClose(); }}>
    <div className="report-drawer" ref={ref} role="dialog" aria-modal="true" aria-label="Detail absensi bulanan">
      <div className="modal-head"><div><h2>{person.name}</h2><p>{person.number} · {person.group_name}{person.class_parallel ? ' / ' + person.class_parallel : ''}</p></div><button type="button" className="icon-btn" aria-label="Tutup detail bulanan" onClick={onClose}><X size={20}/></button></div>
      <h3>{dayLabel(month + '-01', { month: 'long', year: 'numeric' })}</h3>
      {error && <p className="account-error" role="alert">{error}</p>}
      {!detail && !error && <p role="status">Memuat kalender…</p>}
      {detail && <>
        <div className="attendance-calendar" role="group" aria-label="Kalender absensi bulanan">
          {['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'].map(value => <span className="calendar-weekday" key={value}>{value}</span>)}
          {Array.from({ length: calendarOffset(month) }, (_, i) => <span key={'empty-' + i}/>)}
          {monthDays(month).map(value => {
            const entry = entries.find(item => item.day === value);
            const status = entry?.status || '';
            return <button type="button" key={value} aria-label={dayLabel(value) + (status ? ' · ' + status : '')} aria-pressed={value === day} disabled={value > today} className={'calendar-status ' + statusClass(status)} onClick={() => setDay(value)}><span>{Number(value.slice(-2))}</span><small>{shortStatus[status] || '—'}</small></button>;
          })}
        </div>
        <ul className="calendar-legend">{Object.entries(shortStatus).map(([status, short]) => <li key={status}><span className={'status-key ' + statusClass(status)}>{short}</span>{status}</li>)}</ul>
        {selected && <section className="calendar-day-detail" aria-label="Detail tanggal">
          <h3>{dayLabel(day, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })}</h3>
          <p className={'attendance-status ' + statusClass(selected.status)}>{selected.status}{selected.late_minutes ? ' · ' + selected.late_minutes + ' menit' : ''}</p>
          <dl><div><dt>Masuk</dt><dd>{schoolTime(selected.arrived, detail.timezone)}</dd></div><div><dt>Pulang</dt><dd>{selected.arrived && !selected.departed ? 'Belum pulang' : schoolTime(selected.departed, detail.timezone)}</dd></div></dl>
          <p>{selected.note || 'Tanpa keterangan'}</p>
        </section>}
      </>}
    </div>
  </div>;
}
