import type { ScheduleDay, WorkHours } from './attendance';
const days = ['Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'];
const categories = [{ key: 'murid', label: 'Murid' }, { key: 'guru', label: 'Guru' }, { key: 'staf', label: 'Staf' }] as const;
export default function WeeklySchedule({ week, disabled, onChange }: {
    week: ScheduleDay[];
    disabled: boolean;
    onChange: (week: ScheduleDay[]) => void;
}) {
    function update(index: number, category: 'murid' | 'guru' | 'staf', change: Partial<WorkHours>) {
        onChange(week.map((day, i) => i === index ? { ...day, [category]: { ...day[category], ...change } } : day));
    }
    return <div className="weekly-schedule">
    <h3>Jadwal mingguan</h3>
    {week.map((day, index) => <fieldset key={day.day} disabled={disabled}>
      <legend>{days[index]}</legend>
      {categories.map(({ key, label }) => <div className="schedule-hours" key={key}>
        <label className="schedule-active"><input type="checkbox" checked={day[key].active} onChange={event => update(index, key, { active: event.target.checked })}/>{label}<small>{day[key].active ? 'Aktif' : 'Libur'}</small></label>
        <label>Masuk<input aria-label={`${days[index]} ${label} masuk`} type="time" value={day[key].arrival} disabled={!day[key].active || disabled} required onChange={event => update(index, key, { arrival: event.target.value })}/></label>
        <label>Pulang<input aria-label={`${days[index]} ${label} pulang`} type="time" value={day[key].departure} disabled={!day[key].active || disabled} required onChange={event => update(index, key, { departure: event.target.value })}/></label>
      </div>)}
    </fieldset>)}
  </div>;
}
