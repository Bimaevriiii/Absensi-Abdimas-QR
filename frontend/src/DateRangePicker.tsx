import { useState } from 'react';
import { CalendarDays, ChevronLeft, ChevronRight, X } from 'lucide-react';
import { useDialog } from './api';
import { calendarOffset, dayLabel, monthDays, shiftMonth } from './reportDates';

function RangeDialog({ from, to, today, onApply, onClose }: {
  from: string; to: string; today: string; onApply: (from: string, to: string) => void; onClose: () => void;
}) {
  const [start, setStart] = useState(from);
  const [end, setEnd] = useState(to);
  const [month, setMonth] = useState((from || today).slice(0, 7));
  const ref = useDialog<HTMLDivElement>(true, onClose, true);
  const last = end || start;
  const valid = start && last && new Date(last).getTime() - new Date(start).getTime() <= 365 * 86400000;
  function select(day: string) {
    if (!start || end) { setStart(day); setEnd(''); }
    else { setStart(day < start ? day : start); setEnd(day < start ? start : day); }
  }
  return <div className="modal-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) onClose(); }}>
    <div className="modal range-dialog" ref={ref} role="dialog" aria-modal="true" aria-label="Pilih rentang tanggal">
      <div className="modal-head"><h2>Rentang tanggal</h2><button type="button" className="icon-btn" aria-label="Tutup rentang tanggal" onClick={onClose}><X size={20}/></button></div>
      <p className="range-selection" aria-live="polite">{start ? dayLabel(start) : 'Pilih tanggal awal'}{end ? ' – ' + dayLabel(end) : ' · Pilih tanggal akhir atau Terapkan untuk satu hari'}</p>
      <div className="calendar-navigation">
        <button type="button" className="icon-btn" aria-label="Bulan sebelumnya" disabled={month <= '0001-01'} onClick={() => setMonth(shiftMonth(month, -1))}><ChevronLeft size={20}/></button>
        <label>Bulan kalender<input type="month" value={month} min="0001-01" max={today.slice(0, 7)} onChange={event => { if (event.target.value && event.target.value <= today.slice(0, 7)) setMonth(event.target.value); }}/></label>
        <button type="button" className="icon-btn" aria-label="Bulan berikutnya" disabled={month >= today.slice(0, 7)} onClick={() => setMonth(shiftMonth(month, 1))}><ChevronRight size={20}/></button>
      </div>
      <div className="attendance-calendar" role="group" aria-label="Kalender rentang tanggal">
        {['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'].map(day => <span className="calendar-weekday" key={day}>{day}</span>)}
        {Array.from({ length: calendarOffset(month) }, (_, i) => <span key={'empty-' + i}/>)}
        {monthDays(month).map(day => <button type="button" key={day} aria-label={dayLabel(day)} aria-pressed={day === start || day === end} disabled={day > today || day < '0001-01-01'} className={day >= start && day <= last ? 'in-range' : ''} onClick={() => select(day)}>{Number(day.slice(-2))}</button>)}
      </div>
      {!valid && <p className="account-error" role="alert">Pilih periode maksimal 366 hari.</p>}
      <div className="modal-actions"><button type="button" className="btn secondary" onClick={onClose}>Batal</button><button type="button" className="btn" disabled={!valid} onClick={() => { onApply(start, last); onClose(); }}>Terapkan</button></div>
    </div>
  </div>;
}

export default function DateRangePicker({ from, to, today, onChange }: {
  from: string; to: string; today: string; onChange: (from: string, to: string) => void;
}) {
  const [open, setOpen] = useState(false);
  return <div className="range-control"><span>Rentang tanggal</span>
    <button type="button" className="btn secondary" aria-label="Rentang tanggal" aria-haspopup="dialog" onClick={() => setOpen(true)}><CalendarDays size={17}/>{dayLabel(from)} – {dayLabel(to)}</button>
    {open && <RangeDialog from={from} to={to} today={today} onApply={onChange} onClose={() => setOpen(false)}/>}
  </div>;
}
