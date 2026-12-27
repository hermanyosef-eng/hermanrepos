interface Props {
  label: string;
  value: string;
  onChange: (pin: string) => void;
  autoFocus?: boolean;
}

/** PIN 6 digit. Angkanya terlihat supaya tidak salah ketik; one-time-code mencegah browser menawarkan password akun. */
export function PinInput({ label, value, onChange, autoFocus }: Props) {
  return (
    <label className="field">
      {label}
      <input
        required
        dir="ltr"
        inputMode="numeric"
        pattern="[0-9]{6}"
        autoComplete="one-time-code"
        autoFocus={autoFocus}
        value={value}
        onChange={(e) => onChange(e.target.value.replace(/\D/g, "").slice(0, 6))}
        className="glass-input text-center text-2xl font-semibold tracking-[0.4em] tabular-nums"
      />
    </label>
  );
}
