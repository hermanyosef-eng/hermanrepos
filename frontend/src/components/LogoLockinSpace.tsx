interface Props {
  className?: string;
  /** Tampilkan nama "LockinSpace" di samping monogram. */
  withWordmark?: boolean;
}

/** Monogram L & S. File aslinya di public/logo; versi terang dan gelap dipilih lewat CSS supaya tidak berkedip saat dimuat. */
export function LogoLockinSpace({ className = "h-12", withWordmark = false }: Props) {
  const alt = withWordmark ? "" : "LockinSpace";
  return (
    <span className="flex items-center gap-2.5">
      <img src="/logo/lockinspace-logo-light.svg" alt={alt} width={120} height={120} className={`w-auto max-w-none shrink-0 dark:hidden ${className}`} />
      <img src="/logo/lockinspace-logo-dark.svg" alt={alt} width={120} height={120} className={`hidden w-auto max-w-none shrink-0 dark:block ${className}`} />
      {withWordmark && <span className="text-lg font-semibold tracking-[-0.02em]">LockinSpace</span>}
    </span>
  );
}
