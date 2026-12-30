/** Video YouTube dan foto tambahan milik artikel atau event. video berisi ID-nya, bukan alamat bebas. */
export function Showcase({ title, video, photos }: { title: string; video?: string; photos?: string[] }) {
  return (
    <>
      {video && /^[\w-]{11}$/.test(video) && (
        <iframe
          src={`https://www.youtube-nocookie.com/embed/${video}`}
          title={title}
          loading="lazy"
          allow="encrypted-media; picture-in-picture"
          allowFullScreen
          className="glass-panel aspect-video w-full"
        />
      )}
      {!!photos?.length && (
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {photos.map((src) => (
            <li key={src}>
              <a href={src} target="_blank" rel="noopener noreferrer">
                <img src={src} alt="" loading="lazy" className="aspect-square w-full rounded-2xl object-cover" />
              </a>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
