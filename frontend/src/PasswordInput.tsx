import { useState, type ComponentProps } from 'react';
import { Eye, EyeOff } from 'lucide-react';

export default function PasswordInput(props: ComponentProps<'input'>) {
  const [visible, setVisible] = useState(false);
  return <span className="password-field">
    <input {...props} type={visible ? 'text' : 'password'} />
    <button type="button" className="icon-btn" aria-label={visible ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'} aria-pressed={visible} onClick={() => setVisible(!visible)}>
      {visible ? <EyeOff size={19}/> : <Eye size={19}/>}
    </button>
  </span>;
}
