// A4 pada 150 dpi. Poster selalu hitam di atas putih, supaya terbaca kamera dan hemat tinta.
const WIDTH = 1240;
const HEIGHT = 1754;
const QR = 760;

interface Poster {
  qr: HTMLCanvasElement;
  logo: HTMLImageElement | null;
  heading: string;
  space: string;
  steps: string[];
  url: string;
}

/** Memecah teks menjadi baris yang muat di lebar poster. Kata yang terlalu panjang dibiarkan utuh. */
export function wrapText(text: string, fits: (line: string) => boolean): string[] {
  const lines: string[] = [];
  for (const word of text.split(/\s+/).filter(Boolean)) {
    const last = lines.at(-1);
    if (last !== undefined && fits(`${last} ${word}`)) lines[lines.length - 1] = `${last} ${word}`;
    else lines.push(word);
  }
  return lines;
}

/** Menggambar poster dan mengembalikannya sebagai data URL PNG, dipakai untuk unduhan dan cetak. */
export function drawPoster({ qr, logo, heading, space, steps, url }: Poster): string {
  const canvas = document.createElement("canvas");
  canvas.width = WIDTH;
  canvas.height = HEIGHT;
  const g = canvas.getContext("2d");
  if (!g) throw new Error("canvas tidak tersedia");
  const family = getComputedStyle(document.body).fontFamily;
  g.fillStyle = "#ffffff";
  g.fillRect(0, 0, WIDTH, HEIGHT);
  g.textAlign = "center";

  const write = (text: string, y: number, size: number, weight: number, color: string, maxLines: number) => {
    g.font = `${weight} ${size}px ${family}`;
    g.fillStyle = color;
    const lines = wrapText(text, (line) => g.measureText(line).width <= WIDTH - 200).slice(0, maxLines);
    lines.forEach((line, i) => g.fillText(line, WIDTH / 2, y + i * size * 1.25, WIDTH - 160));
    return y + lines.length * size * 1.25;
  };
  if (logo) g.drawImage(logo, WIDTH / 2 - 65, 80, 130, 130);
  let y = write(heading, 310, 76, 700, "#18181b", 2);
  y = write(space, y + 5, 46, 600, "#6d28d9", 2);
  g.imageSmoothingEnabled = false;
  g.drawImage(qr, (WIDTH - QR) / 2, y - 10, QR, QR);
  y += QR + 60;
  for (const step of steps) y = write(step, y, 36, 500, "#18181b", 2) + 12;
  write(url, HEIGHT - 70, 26, 500, "#52525b", 1);
  return canvas.toDataURL("image/png");
}
