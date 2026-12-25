from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

out_dir = Path("docs/dummy-banners")
out_dir.mkdir(parents=True, exist_ok=True)

W, H = 1200, 400

banners = [
    {
        "filename": "banner_1_promo.png",
        "bg_left": (124, 58, 237),   # Electric Violet
        "bg_right": (56, 189, 248),  # Soft Cyan
        "badge": "PROMO • LIMITED TIME",
        "title": "New Year Studio Deal: 25% OFF",
        "subtitle": "Gunakan kode LOCKIN25 untuk booking pertama semua kategori ruang.",
    },
    {
        "filename": "banner_2_seasonal.png",
        "bg_left": (15, 23, 42),     # Deep Slate
        "bg_right": (132, 204, 22),  # Acid Lime accent
        "badge": "SEASON'S GREETINGS",
        "title": "Selamat Tahun Baru dari LockinSpace",
        "subtitle": "Semoga tahun ini penuh karya, kolaborasi, dan proyek terbaikmu.",
    },
    {
        "filename": "banner_3_announcement.png",
        "bg_left": (13, 148, 136),   # Teal / Space Owner accent
        "bg_right": (99, 102, 241),  # Indigo
        "badge": "NEW FEATURE",
        "title": "Kelola Banyak Room dalam 1 Space",
        "subtitle": "Atur harga, kapasitas, dan jadwal terpisah untuk setiap ruangan.",
    },
]

def load_font(size):
    for name in [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
        "/System/Library/Fonts/Helvetica.ttc",
        "arial.ttf",
    ]:
        try:
            return ImageFont.truetype(name, size)
        except Exception:
            pass
    return ImageFont.load_default()

for b in banners:
    img = Image.new("RGB", (W, H), b["bg_left"])
    draw = ImageDraw.Draw(img)

    # Smooth horizontal gradient
    for x in range(W):
        t = x / (W - 1)
        r = int(b["bg_left"][0] * (1 - t) + b["bg_right"][0] * t)
        g = int(b["bg_left"][1] * (1 - t) + b["bg_right"][1] * t)
        bl = int(b["bg_left"][2] * (1 - t) + b["bg_right"][2] * t)
        draw.line([(x, 0), (x, H)], fill=(r, g, bl))

    # Decorative frosted circle
    overlay = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    od = ImageDraw.Draw(overlay)
    od.ellipse([860, -80, 1280, 340], fill=(255, 255, 255, 42))
    od.ellipse([960, 180, 1220, 440], fill=(255, 255, 255, 28))
    od.rounded_rectangle([64, 68, 300, 108], radius=20, fill=(255, 255, 255, 55))
    img = Image.alpha_composite(img.convert("RGBA"), overlay)
    draw = ImageDraw.Draw(img)

    draw.text((84, 78), b["badge"], fill=(255, 255, 255), font=load_font(16))
    draw.text((64, 140), b["title"], fill=(255, 255, 255), font=load_font(46))
    draw.text((64, 215), b["subtitle"], fill=(241, 245, 249), font=load_font(22))

    out_path = out_dir / b["filename"]
    img.convert("RGB").save(out_path, "PNG", optimize=True)
    print(f"Created {out_path} ({W}x{H})")