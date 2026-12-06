#!/usr/bin/env python3
"""Превью для README: анимация docs/demo.webp и обложка docs/social-preview.jpg.

Кадры берутся из демо-тестов:
  DEMO_OUT=/tmp/demo/pc  go test -tags demo -run TestDemo ./cmd/pc
  DEMO_OUT=/tmp/demo/con go test -tags demo -run TestDemo ./cmd/console
  python3 tools/previews.py /tmp/demo
"""
import glob, math, os, sys
from PIL import Image, ImageDraw, ImageFilter, ImageFont

SRC = sys.argv[1]
OUT = os.path.join(os.path.dirname(__file__), "..", "docs")
BG = (11, 12, 15)
LIME = (197, 242, 92)
INTER = "/usr/share/fonts/opentype/inter/Inter-{}.otf"

def font(w, size):
    return ImageFont.truetype(INTER.format(w), size)

def glow(size, center, radius, color, strength):
    """мягкое пятно света"""
    w, h = size
    m = Image.new("L", (w // 4, h // 4), 0)
    d = ImageDraw.Draw(m)
    cx, cy, r = center[0] // 4, center[1] // 4, radius // 4
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=int(255 * strength))
    m = m.filter(ImageFilter.GaussianBlur(r / 2)).resize(size, Image.BICUBIC)
    layer = Image.new("RGB", size, color)
    return layer, m

def background(size, glows):
    im = Image.new("RGB", size, BG)
    for g in glows:
        layer, m = glow(size, *g)
        im.paste(layer, (0, 0), m)
    return im

def shadow(im, box, radius, blur, opacity, offset=(0, 18)):
    w, h = im.size
    m = Image.new("L", (w, h), 0)
    x0, y0, x1, y1 = box
    ImageDraw.Draw(m).rounded_rectangle([x0 + offset[0], y0 + offset[1], x1 + offset[0], y1 + offset[1]], radius, fill=int(255 * opacity))
    m = m.filter(ImageFilter.GaussianBlur(blur))
    im.paste(Image.new("RGB", (w, h), (0, 0, 0)), (0, 0), m)

def app_icon(size, fg=LIME):
    S = size * 8
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle([0, 0, S - 1, S - 1], radius=S // 4, fill=fg)
    d.rounded_rectangle([S * .16, S * .34, S * .84, S * .68], radius=S * .17, fill=BG + (255,))
    for cx, cy, r in [(.33, .51, .07), (.64, .47, .05), (.72, .56, .05)]:
        d.ellipse([S * (cx - r), S * (cy - r), S * (cx + r), S * (cy + r)], fill=fg)
    return im.resize((size, size), Image.LANCZOS)

# ---------- окно Windows вокруг кадра программы ----------
def window_chrome(cw, ch, k=1.0):
    """рамка окна (RGBA) и смещение области содержимого; k — масштаб"""
    bar = int(64 * k)
    W, H = cw, ch + bar
    S = 2
    im = Image.new("RGBA", (W * S, H * S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    r = int(16 * k * S)
    d.rounded_rectangle([0, 0, W * S - 1, H * S - 1], r, fill=BG + (255,), outline=(52, 55, 62, 255), width=max(2, int(2 * k)))
    im = im.resize((W, H), Image.LANCZOS)
    ic = app_icon(int(30 * k))
    im.alpha_composite(ic, (int(22 * k), (bar - ic.size[1]) // 2))
    d = ImageDraw.Draw(im)
    d.text((int(64 * k), bar // 2), "BrickPad", font=font("Regular", int(24 * k)), fill=(230, 232, 236), anchor="lm")
    # кнопки окна
    cy = bar // 2
    gx = W - int(36 * k)
    g = (200, 202, 208)
    s = int(9 * k)
    d.line([gx - s, cy - s, gx + s, cy + s], fill=g, width=max(1, int(2 * k)))
    d.line([gx - s, cy + s, gx + s, cy - s], fill=g, width=max(1, int(2 * k)))
    gx -= int(92 * k)
    d.rectangle([gx - s, cy - s, gx + s, cy + s], outline=(110, 112, 118), width=max(1, int(2 * k)))
    gx -= int(92 * k)
    d.line([gx - s, cy, gx + s, cy], fill=g, width=max(1, int(2 * k)))
    return im, (0, bar)

def window_outline(W, H, k=1.0):
    S = 2
    im = Image.new("RGBA", (W * S, H * S), (0, 0, 0, 0))
    ImageDraw.Draw(im).rounded_rectangle([0, 0, W * S - 1, H * S - 1], int(16 * k * S), outline=(52, 55, 62, 255), width=max(2, int(2 * k)))
    return im.resize((W, H), Image.LANCZOS)

def round_corners(im, r):
    """срезать углы кадра, чтобы не вылезал за скруглённую рамку"""
    return im

# ---------- стилизованная приставка ----------
def device(screen_w):
    """корпус приставки (RGBA) и прямоугольник экрана"""
    k = screen_w / 480
    W, H = int(560 * k), int(800 * k)
    S = 3
    im = Image.new("RGBA", (W * S, H * S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    u = lambda v: int(v * k * S)
    body = (36, 38, 44, 255)
    edge = (58, 61, 69, 255)
    d.rounded_rectangle([0, 0, W * S - 1, H * S - 1], u(56), fill=body, outline=edge, width=u(3))
    # блик сверху
    d.rounded_rectangle([u(6), u(6), W * S - u(6), u(60)], u(50), fill=(44, 46, 53, 255))
    d.rectangle([u(6), u(40), W * S - u(6), u(70)], fill=body)
    # рамка экрана
    sx, sy = u(40), u(48)
    d.rounded_rectangle([sx - u(14), sy - u(14), sx + u(480) + u(14), sy + u(360) + u(14)], u(18), fill=(14, 15, 18, 255))
    ink = (22, 23, 27, 255)
    key = (52, 55, 63, 255)
    # крестовина и ABXY под экраном
    cx, cy = u(130), u(530)
    a, b = u(26), u(80)
    d.rounded_rectangle([cx - a, cy - b, cx + a, cy + b], u(10), fill=ink)
    d.rounded_rectangle([cx - b, cy - a, cx + b, cy + a], u(10), fill=ink)
    for dx, dy in [(0, -58), (58, 0), (0, 58), (-58, 0)]:
        x, y = u(430) + u(dx), u(530) + u(dy)
        r = u(28)
        d.ellipse([x - r, y - r, x + r, y + r], fill=ink)
    # FN1 FN2 по центру между ними
    for x in (u(250), u(310)):
        d.rounded_rectangle([x - u(22), u(470) - u(8), x + u(22), u(470) + u(8)], u(8), fill=ink)
    # стики под крестовиной и кнопками
    for x in (u(150), u(410)):
        y = u(668)
        r = u(52)
        d.ellipse([x - r, y - r, x + r, y + r], fill=(18, 19, 23, 255))
        r = u(39)
        d.ellipse([x - r, y - r, x + r, y + r], fill=key)
    # снизу MENU SELECT START
    for x in (u(214), u(280), u(346)):
        d.rounded_rectangle([x - u(22), u(752) - u(8), x + u(22), u(752) + u(8)], u(8), fill=ink)
    im = im.resize((W, H), Image.LANCZOS)
    return im, (int(40 * k), int(48 * k), int(40 * k) + screen_w, int(48 * k) + int(360 * k))

pc_frames = sorted(glob.glob(os.path.join(SRC, "pc", "*.png")))
con_frames = sorted(glob.glob(os.path.join(SRC, "con", "*.png")))
pc0 = Image.open(pc_frames[0]).convert("RGB")
PW, PH = pc0.size  # 880x632 (масштаб 200 %)

# ================= анимация demo.webp =================
CW, CH = 1700, 900
win, (wx_off, wy_off) = window_chrome(PW, PH)
dev, scr = device(400)
DX, DY = 110, (CH - dev.size[1]) // 2
WX, WY = CW - PW - 110, (CH - win.size[1]) // 2

base = background((CW, CH), [((260, 120), 560, (90, 190, 70), 0.18), ((1500, 820), 520, (80, 120, 255), 0.10)])
shadow(base, (DX, DY, DX + dev.size[0], DY + dev.size[1]), 56, 34, 0.55)
shadow(base, (WX, WY, WX + win.size[0], WY + win.size[1]), 16, 34, 0.6)
base = base.convert("RGBA")
base.alpha_composite(dev, (DX, DY))
base.alpha_composite(win, (WX, WY))
# связь по Wi-Fi между приставкой и окном
d = ImageDraw.Draw(base)
mx0, mx1, my = DX + dev.size[0] + 18, WX - 18, CH // 2
for i, x in enumerate(range(mx0, mx1, 16)):
    d.ellipse([x - 3, my - 3, x + 3, my + 3], fill=LIME + (90 + int(120 * i / max(1, (mx1 - mx0) // 16)),))
lbl = "Wi-Fi"
f = font("SemiBold", 22)
tw = d.textlength(lbl, font=f)
cxm = (mx0 + mx1) // 2
d.rounded_rectangle([cxm - tw / 2 - 16, my - 44 - 18, cxm + tw / 2 + 16, my - 44 + 18], 18, fill=(28, 30, 36, 255))
d.text((cxm, my - 44), lbl, font=f, fill=LIME, anchor="mm")
base = base.convert("RGB")

# маска содержимого: нижние углы скруглены как у окна
content_mask = Image.new("L", (PW * 2, PH * 2), 0)
ImageDraw.Draw(content_mask).rounded_rectangle([2, -40, PW * 2 - 3, PH * 2 - 3], 30, fill=255)
content_mask = content_mask.resize((PW, PH), Image.LANCZOS)
outline = window_outline(*win.size)
frames = []
sw, sh = scr[2] - scr[0], scr[3] - scr[1]
for pf, cf in zip(pc_frames, con_frames):
    im = base.copy()
    im.paste(Image.open(pf).convert("RGB"), (WX + wx_off, WY + wy_off), content_mask)
    im.paste(outline, (WX, WY), outline)
    im.paste(Image.open(cf).convert("RGB").resize((sw, sh), Image.LANCZOS), (DX + scr[0], DY + scr[1]))
    frames.append(im.resize((1280, int(CH * 1280 / CW)), Image.LANCZOS))
frames[0].save(os.path.join(OUT, "demo.webp"), save_all=True, append_images=frames[1:], duration=40, loop=0, quality=82, method=5)


# ================= обложка social-preview.jpg =================
SW, SH = 1280, 640
cov = background((SW, SH), [((40, 20), 460, (90, 190, 70), 0.22)])
# окно справа, уходит за край
k = 0.86
pcs = Image.open(pc_frames[int(7.7 * 25)]).convert("RGB")
pcs = pcs.resize((int(PW * k), int(PH * k)), Image.LANCZOS)
w2, (ox, oy) = window_chrome(pcs.size[0], pcs.size[1], k)
X2, Y2 = 668, 78
shadow(cov, (X2, Y2, X2 + w2.size[0], Y2 + w2.size[1]), 14, 30, 0.6)
cov = cov.convert("RGBA")
cov.alpha_composite(w2, (X2, Y2))
cov.paste(pcs, (X2 + ox, Y2 + oy))
d = ImageDraw.Draw(cov)
# текст слева
ic = app_icon(64)
cov.alpha_composite(ic, (72, 132))
d.text((156, 164), "BrickPad", font=font("Bold", 60), fill=(240, 242, 246), anchor="lm")
d.text((72, 236), "TrimUI Brick Pro как геймпад", font=font("Medium", 32), fill=(220, 223, 229))
d.text((72, 276), "Xbox 360 для Windows", font=font("Medium", 32), fill=(220, 223, 229))
chips = [["По Wi-Fi", "Xbox 360 · XInput"], ["Трей и автозапуск", "Установщик"], ["NextUI · tg5040"]]
f = font("Regular", 21)
y = 346
for row in chips:
    x = 72
    for c in row:
        tw = d.textlength(c, font=f)
        d.rounded_rectangle([x, y, x + tw + 32, y + 42], 9, fill=(26, 28, 34), outline=(48, 51, 59), width=1)
        d.text((x + 16, y + 21), c, font=f, fill=(222, 225, 231), anchor="lm")
        x += tw + 32 + 10
    y += 52
d.text((72, 532), "Бесплатно · открытый код · Windows 10/11", font=font("Regular", 21), fill=(140, 146, 158))
cov.convert("RGB").save(os.path.join(OUT, "social-preview.jpg"), quality=90)
print("ok", len(frames), "кадров")
