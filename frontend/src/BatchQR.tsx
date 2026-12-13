import { useState } from 'react';
import { Download } from 'lucide-react';
import type { Person } from './attendance';

export default function BatchQR({ people, school }: { people: Person[]; school: string }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [progress, setProgress] = useState(0);
  const active = people.filter(person => person.active);

  async function download() {
    setBusy(true);
    setError('');
    setProgress(0);
    try {
      const [{ jsPDF }, { default: QRCode }] = await Promise.all([import('jspdf'), import('qrcode')]);
      const pdf = new jsPDF({ unit: 'mm', format: 'a4' });
      for (let index = 0; index < active.length; index++) {
        const person = active[index];
        if (index > 0 && index % 6 === 0) pdf.addPage();
        const x = 12 + (index % 2) * 96;
        const y = 12 + Math.floor((index % 6) / 2) * 92;
        pdf.setDrawColor(190, 205, 200);
        pdf.roundedRect(x, y, 90, 86, 3, 3);
        pdf.setTextColor(21, 63, 57);
        pdf.setFontSize(10);
        pdf.text(pdf.splitTextToSize(school, 80).slice(0, 2), x + 45, y + 7, { align: 'center' });
        const image = await QRCode.toDataURL('HADIR:' + person.token, {
          width: 420, margin: 4, errorCorrectionLevel: 'M',
        });
        pdf.addImage(image, 'PNG', x + 23, y + 15, 44, 44);
        let nameSize = 11;
        pdf.setFontSize(nameSize);
        while (pdf.splitTextToSize(person.name, 80).length > 2 && nameSize > 6) {
          pdf.setFontSize(--nameSize);
        }
        pdf.text(pdf.splitTextToSize(person.name, 80), x + 45, y + 64, { align: 'center' });
        pdf.setFontSize(9);
        pdf.text(person.number, x + 45, y + 75, { align: 'center' });
        const kind = person.role === 'murid' ? 'Murid' : person.employee_category === 'staf' ? 'Staf' : 'Guru';
        const parallel = person.role === 'murid' && person.class_parallel ? ' / ' + person.class_parallel : '';
        pdf.text(pdf.splitTextToSize(`${kind} · ${person.group_name}${parallel}`, 80).slice(0, 1), x + 45, y + 81, { align: 'center' });
        setProgress(index + 1);
        if (index % 6 === 5) await new Promise(resolve => setTimeout(resolve, 0));
      }
      pdf.save('kartu-qr-serentak.pdf');
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'PDF gagal dibuat.');
    } finally {
      setBusy(false);
    }
  }

  return <div className="batch-qr">
    <button className="btn secondary" disabled={busy || !active.length} onClick={() => void download()}>
      <Download size={17}/>{busy ? `Membuat kartu ${progress}…` : 'Unduh semua kartu PDF'}
    </button>
    {error && <p className="account-error" role="alert">{error}</p>}
  </div>;
}
