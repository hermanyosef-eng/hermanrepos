export function Check({ name, label, on }: { name: string; label: string; on: boolean }) {
  return (
    <label className="flex items-center gap-3 font-semibold sm:col-span-2">
      <input type="checkbox" name={name} defaultChecked={on} className="size-5 accent-brand" />
      {label}
    </label>
  );
}
