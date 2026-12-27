interface Props {
  label: string;
  on: boolean;
  disabled?: boolean;
  onClick: () => void;
}

export function Toggle({ label, on, disabled, onClick }: Props) {
  return (
    <button type="button" role="switch" aria-checked={on} aria-label={label} disabled={disabled} onClick={onClick} className="flex min-h-11 items-center">
      <span aria-hidden className={`flex h-7 w-12 rounded-full p-1 transition-colors duration-300 ${on ? "bg-emerald-600 dark:bg-emerald-400" : "bg-zinc-500/50"}`}>
        <span className={`size-5 rounded-full bg-white shadow-sm transition-transform duration-300 dark:bg-ink ${on ? "translate-x-5 rtl:-translate-x-5" : ""}`} />
      </span>
    </button>
  );
}
