import { useState } from 'react';
import type { ScheduleDay, WorkHours } from './attendance';
const days = ['Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'];
const categories = [{ key: 'murid', label: 'Murid' }, { key: 'guru', label: 'Guru' }, { key: 'staf', label: 'Staf' }] as const;
export function validateWeeklySchedule(week: ScheduleDay[]): string {
  for (const [index, day] of week.entries()) {
    for (const { key, label } of categories) {
      if (!day[key].arrival || !day[key].departure || day[key].departure <= day[key].arrival) {
        return `${days[index]} · ${label}. Jam pulang harus setelah jam masuk.`;
      }
    }
  }
  return '';
}
export default function WeeklySchedule({ week, disabled, onChange }: {
  week: ScheduleDay[]; disabled: boolean; onChange: (week: ScheduleDay[]) => void;
}) {
  const [selected, setSelected] = useState(0);
  function update(category: 'murid' | 'guru' | 'staf', change: Partial<WorkHours>) {
    onChange(week.map((day, i) => i === selected ? { ...day, [category]: { ...day[category], ...change } } : day));
  }
  function invalid(hours: WorkHours) { return !hours.arrival || !hours.departure || hours.departure <= hours.arrival; }
  const day = week[selected];
  return <div className="weekly-schedule">
    <h3>Jadwal mingguan</h3>
    <div className="schedule-days" role="group" aria-label="Pilih hari jadwal">
      {week.map((entry, index) => <button key={entry.day} type="button" aria-pressed={selected === index} onClick={() => setSelected(index)} className={selected === index ? 'active' : ''}>
        {days[index]}{categories.some(({ key }) => invalid(entry[key])) && <span aria-label="Jam perlu diperbaiki">!</span>}
      </button>)}
    </div>
    {day && <fieldset disabled={disabled}>
      <legend>{days[selected]}</legend>
      {categories.map(({ key, label }) => <div className="schedule-hours" key={key}>
        <label className="schedule-active"><input type="checkbox" checked={day[key].active} onChange={event => update(key, { active: event.target.checked })}/>{label}<small>{day[key].active ? 'Aktif' : 'Libur'}</small></label>
        <label>Masuk<input aria-label={`${days[selected]} ${label} masuk`} type="time" value={day[key].arrival} disabled={!day[key].active || disabled} required onChange={event => update(key, { arrival: event.target.value })}/></label>
        <label>Pulang<input aria-label={`${days[selected]} ${label} pulang`} type="time" value={day[key].departure} disabled={!day[key].active || disabled} aria-invalid={invalid(day[key])} required onChange={event => update(key, { departure: event.target.value })}/></label>
        {invalid(day[key]) && <p className="schedule-error" role="alert">{days[selected]} · {label}. Jam pulang harus setelah jam masuk.</p>}
      </div>)}
    </fieldset>}
  </div>;
}
